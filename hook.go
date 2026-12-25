package lumo

import "runtime"

// Err is nil when the call had no error. Entry is only valid while the hook runs.
type Entry struct {
	Level    Level
	Err      error
	context  []contextItem
	callerPC uintptr
}

type hook struct {
	minLevel Level
	run      func(Entry)
}

// Reports every entry from minLevel up, which is LevelWarn or higher. It replaces the
// previous hook, and nil removes it.
//
// The hook runs inside the log call, before it returns, and on several goroutines at once. It must
// be fast and must not log anything itself.
func SetHook(minLevel Level, run func(Entry)) {
	if run == nil {
		l.hook.Store(nil)
		return
	}

	l.hook.Store(&hook{minLevel: max(minLevel, LevelWarn), run: run})
}

// Same labels as in LumoError.Include. The newest value wins when a label was included twice.
func (e Entry) Value(label string) (any, bool) {
	for i := len(e.context) - 1; i >= 0; i-- {
		if e.context[i].Label == label {
			return e.context[i].Value, true
		}
	}
	return nil, false
}

// Full name of the function that logged, such as "example.com/app/store.(*Store).Open".
func (e Entry) Function() string {
	// A return address may already belong to the next function.
	fn := runtime.FuncForPC(e.callerPC - 1)
	if fn == nil {
		return ""
	}
	return fn.Name()
}

func firstError(msgOrErr any, args []any) error {
	if err, ok := msgOrErr.(error); ok && !isNilError(err) {
		return err
	}
	for _, arg := range args {
		if err, ok := arg.(error); ok && !isNilError(err) {
			return err
		}
	}
	return nil
}
