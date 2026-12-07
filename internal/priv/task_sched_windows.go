//go:build windows

package priv

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-ole/go-ole"
	"golang.org/x/sys/windows"
)

const (
	taskFolderProgID          = "Schedule.Service"
	taskActionExec            = 0
	taskLogonInteractiveToken = 3
	taskRunLevelHighest       = 1
	taskCreateOrUpdate        = 6
	taskInstancesParallel     = 0

	rpcEChangedMode = 0x80010106
	sFalse          = 0x1
	hrFileNotFound  = 0x80070002
	hrPathNotFound  = 0x80070003
	hrNotFound      = 0x80070490
)

var errTaskNotReady = errors.New("管理员启动任务不存在或已过期")

type execTaskSpec struct {
	execute     string
	arguments   string
	workDir     string
	userID      string
	description string
	runLevel    int32
}

type schedSession struct {
	uninit func()
	unk    *ole.IUnknown
	svc    *ole.IDispatch
}

func withTaskSession(fn func(*schedSession) error) error {
	s, err := openTaskSession()
	if err != nil {
		return err
	}
	defer s.close()
	return fn(s)
}

func openTaskSession() (*schedSession, error) {
	uninit, err := initTaskCOM()
	if err != nil {
		return nil, err
	}
	s := &schedSession{uninit: uninit}
	unk, err := oleutilCreate()
	if err != nil {
		s.close()
		return nil, err
	}
	s.unk = unk
	disp, err := unk.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		s.close()
		return nil, err
	}
	s.svc = disp
	connected, err := s.svc.CallMethod("Connect")
	clearVariant(connected)
	if err != nil {
		s.close()
		return nil, err
	}
	return s, nil
}

func oleutilCreate() (*ole.IUnknown, error) {
	clsid, err := ole.CLSIDFromProgID(taskFolderProgID)
	if err != nil {
		return nil, err
	}
	return ole.CreateInstance(clsid, ole.IID_IUnknown)
}

func (s *schedSession) close() {
	if s == nil {
		return
	}
	if s.svc != nil {
		s.svc.Release()
		s.svc = nil
	}
	if s.unk != nil {
		s.unk.Release()
		s.unk = nil
	}
	if s.uninit != nil {
		s.uninit()
		s.uninit = nil
	}
}

func initTaskCOM() (func(), error) {
	uninit, err := tryInitCOM(ole.COINIT_APARTMENTTHREADED)
	if err == nil {
		return uninit, nil
	}
	if !isCOMCode(err, rpcEChangedMode) {
		return nil, err
	}
	return tryInitCOM(ole.COINIT_MULTITHREADED)
}

func tryInitCOM(model uint32) (func(), error) {
	err := ole.CoInitializeEx(0, model)
	if err == nil || isCOMCode(err, sFalse) {
		return ole.CoUninitialize, nil
	}
	return nil, err
}

func (s *schedSession) folder(name string, create bool) (*ole.IDispatch, error) {
	root, err := callDispatch(s.svc, "GetFolder", `\`)
	if err != nil {
		return nil, err
	}
	defer root.Release()

	folder, err := callDispatch(root, "GetFolder", `\`+name)
	if err == nil {
		return folder, nil
	}
	if !create || !isMissingTask(err) {
		return nil, err
	}
	return callDispatch(root, "CreateFolder", name, nil)
}

func registerExecTask(folderName, taskName string, spec execTaskSpec) error {
	return withTaskSession(func(s *schedSession) error {
		folder, err := s.folder(folderName, true)
		if err != nil {
			return err
		}
		defer folder.Release()

		def, err := callDispatch(s.svc, "NewTask", int32(0))
		if err != nil {
			return err
		}
		defer def.Release()
		if err := fillExecTask(def, spec); err != nil {
			return err
		}

		registered, err := callDispatch(folder, "RegisterTaskDefinition",
			taskName,
			def,
			int32(taskCreateOrUpdate),
			nil,
			nil,
			int32(taskLogonInteractiveToken),
			"",
		)
		if err != nil {
			return err
		}
		registered.Release()
		return nil
	})
}

func fillExecTask(def *ole.IDispatch, spec execTaskSpec) error {
	info, err := propDispatch(def, "RegistrationInfo")
	if err != nil {
		return err
	}
	defer info.Release()
	if err := putProp(info, "Description", spec.description); err != nil {
		return err
	}

	principal, err := propDispatch(def, "Principal")
	if err != nil {
		return err
	}
	defer principal.Release()
	if err := putProp(principal, "UserId", spec.userID); err != nil {
		return err
	}
	if err := putProp(principal, "LogonType", int32(taskLogonInteractiveToken)); err != nil {
		return err
	}
	if err := putProp(principal, "RunLevel", spec.runLevel); err != nil {
		return err
	}

	settings, err := propDispatch(def, "Settings")
	if err != nil {
		return err
	}
	defer settings.Release()
	for _, prop := range []struct {
		name string
		val  any
	}{
		{"Enabled", true},
		{"AllowDemandStart", true},
		{"StartWhenAvailable", true},
		{"DisallowStartIfOnBatteries", false},
		{"StopIfGoingOnBatteries", false},
		{"MultipleInstances", int32(taskInstancesParallel)},
		{"ExecutionTimeLimit", "PT0S"},
	} {
		if err := putProp(settings, prop.name, prop.val); err != nil {
			return err
		}
	}

	actions, err := propDispatch(def, "Actions")
	if err != nil {
		return err
	}
	defer actions.Release()
	action, err := callDispatch(actions, "Create", int32(taskActionExec))
	if err != nil {
		return err
	}
	defer action.Release()
	if err := putProp(action, "Path", spec.execute); err != nil {
		return err
	}
	if err := putProp(action, "Arguments", spec.arguments); err != nil {
		return err
	}
	return putProp(action, "WorkingDirectory", spec.workDir)
}

func deleteExecTask(folderName, taskName string) error {
	return withTaskSession(func(s *schedSession) error {
		folder, err := s.folder(folderName, false)
		if err != nil {
			if isMissingTask(err) {
				return nil
			}
			return err
		}
		defer folder.Release()
		v, err := folder.CallMethod("DeleteTask", taskName, int32(0))
		clearVariant(v)
		if err != nil && !isMissingTask(err) {
			return err
		}
		return nil
	})
}

func deleteTaskFolder(name string) error {
	return withTaskSession(func(s *schedSession) error {
		root, err := callDispatch(s.svc, "GetFolder", `\`)
		if err != nil {
			return err
		}
		defer root.Release()
		v, err := root.CallMethod("DeleteFolder", name, int32(0))
		clearVariant(v)
		if err != nil && !isMissingTask(err) {
			return err
		}
		return nil
	})
}

func readExecTask(folderName, taskName string) (execute, args string, err error) {
	err = withTaskSession(func(s *schedSession) error {
		folder, err := s.folder(folderName, false)
		if err != nil {
			if isMissingTask(err) {
				return errTaskNotReady
			}
			return err
		}
		defer folder.Release()
		execute, args, err = readFolderExec(folder, taskName)
		return err
	})
	return execute, args, err
}

func readFolderExec(folder *ole.IDispatch, taskName string) (string, string, error) {
	task, err := callDispatch(folder, "GetTask", taskName)
	if err != nil {
		if isMissingTask(err) {
			return "", "", errTaskNotReady
		}
		return "", "", err
	}
	defer task.Release()

	def, err := propDispatch(task, "Definition")
	if err != nil {
		return "", "", err
	}
	defer def.Release()
	actions, err := propDispatch(def, "Actions")
	if err != nil {
		return "", "", err
	}
	defer actions.Release()
	count, err := propInt(actions, "Count")
	if err != nil {
		return "", "", err
	}
	if count < 1 {
		return "", "", errTaskNotReady
	}
	action, err := indexedItem(actions, 1)
	if err != nil {
		return "", "", err
	}
	defer action.Release()
	execute, err := propString(action, "Path")
	if err != nil {
		return "", "", err
	}
	args, err := propString(action, "Arguments")
	if err != nil {
		return "", "", err
	}
	return execute, args, nil
}

func runExecTask(folderName, taskName string) error {
	return withTaskSession(func(s *schedSession) error {
		folder, err := s.folder(folderName, false)
		if err != nil {
			if isMissingTask(err) {
				return errTaskNotReady
			}
			return err
		}
		defer folder.Release()
		task, err := callDispatch(folder, "GetTask", taskName)
		if err != nil {
			if isMissingTask(err) {
				return errTaskNotReady
			}
			return err
		}
		defer task.Release()
		v, err := task.CallMethod("Run", nil)
		clearVariant(v)
		return err
	})
}

func callDispatch(obj *ole.IDispatch, method string, args ...any) (*ole.IDispatch, error) {
	v, err := obj.CallMethod(method, args...)
	if err != nil {
		clearVariant(v)
		return nil, fmt.Errorf("%s：%w", method, err)
	}
	defer clearVariant(v)
	disp, err := takeDispatch(v)
	if err != nil {
		return nil, fmt.Errorf("%s：%w", method, err)
	}
	return disp, nil
}

// indexedItem reads a 1-based COM collection entry. IActionCollection.Item is an
// indexed property; CallMethod returns DISP_E_MEMBERNOTFOUND on some Windows
// images, including GitHub-hosted runners.
func indexedItem(collection *ole.IDispatch, index int32) (*ole.IDispatch, error) {
	v, err := collection.GetProperty("Item", index)
	if err != nil {
		clearVariant(v)
		v, err = collection.CallMethod("Item", index)
	}
	if err != nil {
		clearVariant(v)
		return nil, fmt.Errorf("Item：%w", err)
	}
	defer clearVariant(v)
	disp, err := takeDispatch(v)
	if err != nil {
		return nil, fmt.Errorf("Item：%w", err)
	}
	return disp, nil
}

func propDispatch(obj *ole.IDispatch, name string) (*ole.IDispatch, error) {
	v, err := obj.GetProperty(name)
	if err != nil {
		clearVariant(v)
		return nil, err
	}
	defer clearVariant(v)
	disp, err := takeDispatch(v)
	if err != nil {
		return nil, fmt.Errorf("%s：%w", name, err)
	}
	return disp, nil
}

func takeDispatch(v *ole.VARIANT) (*ole.IDispatch, error) {
	if v == nil {
		return nil, errors.New("空返回值")
	}
	switch v.VT {
	case ole.VT_DISPATCH:
		d := v.ToIDispatch()
		if d == nil {
			return nil, errors.New("空对象")
		}
		d.AddRef()
		return d, nil
	case ole.VT_UNKNOWN:
		u := v.ToIUnknown()
		if u == nil {
			return nil, errors.New("空对象")
		}
		return u.QueryInterface(ole.IID_IDispatch)
	default:
		return nil, fmt.Errorf("意外的返回类型 %d", v.VT)
	}
}

func putProp(obj *ole.IDispatch, name string, val any) error {
	v, err := obj.PutProperty(name, val)
	clearVariant(v)
	if err != nil {
		return fmt.Errorf("设置 %s：%w", name, err)
	}
	return nil
}

func propString(obj *ole.IDispatch, name string) (string, error) {
	v, err := obj.GetProperty(name)
	if err != nil {
		clearVariant(v)
		return "", err
	}
	defer clearVariant(v)
	switch v.VT {
	case ole.VT_BSTR:
		return v.ToString(), nil
	case ole.VT_EMPTY, ole.VT_NULL:
		return "", nil
	default:
		if s, ok := v.Value().(string); ok {
			return s, nil
		}
		return "", fmt.Errorf("%s 不是字符串", name)
	}
}

func propInt(obj *ole.IDispatch, name string) (int32, error) {
	v, err := obj.GetProperty(name)
	if err != nil {
		clearVariant(v)
		return 0, err
	}
	defer clearVariant(v)
	switch n := v.Value().(type) {
	case int32:
		return n, nil
	case int16:
		return int32(n), nil
	case int64:
		return int32(n), nil
	case int:
		return int32(n), nil
	case uint32:
		return int32(n), nil
	default:
		return 0, fmt.Errorf("%s 不是整数", name)
	}
}

func clearVariant(v *ole.VARIANT) {
	if v != nil {
		_ = v.Clear()
	}
}

func explainCOM(err error) error {
	if err == nil || strings.Contains(err.Error(), "设置 ") {
		return err
	}
	sc, ok := exceptionSCODE(err)
	if !ok || sc == 0 {
		var oe *ole.OleError
		if errors.As(err, &oe) {
			sc = uint32(oe.Code())
		}
	}
	if sc == 0 {
		return err
	}
	msg := formatHRESULT(sc)
	if msg == "" || strings.Contains(msg, "发生意外") {
		return err
	}
	return errors.New(msg)
}

func formatHRESULT(code uint32) string {
	buf := make([]uint16, 512)
	n, err := windows.FormatMessage(
		windows.FORMAT_MESSAGE_FROM_SYSTEM|windows.FORMAT_MESSAGE_IGNORE_INSERTS,
		0,
		code,
		0,
		buf,
		nil,
	)
	if err != nil || n == 0 {
		return ""
	}
	return strings.TrimSpace(windows.UTF16ToString(buf[:n]))
}

func isCOMCode(err error, code uint32) bool {
	var oe *ole.OleError
	if !errors.As(err, &oe) {
		return false
	}
	return uint32(oe.Code()) == code
}

func isMissingTask(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, errTaskNotReady) {
		return true
	}
	if isCOMCode(err, hrFileNotFound) || isCOMCode(err, hrPathNotFound) || isCOMCode(err, hrNotFound) {
		return true
	}
	if sc, ok := exceptionSCODE(err); ok {
		switch sc {
		case hrFileNotFound, hrPathNotFound, hrNotFound, 2, 3:
			return true
		}
	}
	msg := err.Error()
	lower := strings.ToLower(msg)
	return strings.Contains(lower, "80070002") ||
		strings.Contains(lower, "80070003") ||
		strings.Contains(lower, "cannot find") ||
		strings.Contains(lower, "does not exist") ||
		strings.Contains(msg, "找不到") ||
		strings.Contains(msg, "不存在")
}

func exceptionSCODE(err error) (uint32, bool) {
	var oe *ole.OleError
	if !errors.As(err, &oe) || oe.SubError() == nil {
		return 0, false
	}
	switch ex := oe.SubError().(type) {
	case ole.EXCEPINFO:
		return ex.SCODE(), true
	case *ole.EXCEPINFO:
		return ex.SCODE(), true
	default:
		return 0, false
	}
}
