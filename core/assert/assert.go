package assert

import "fmt"

func NoError(err error, msgAndArgs ...any) {
	if err == nil {
		return
	}

	message := "unexpected error"
	if len(msgAndArgs) > 0 {
		message = format(msgAndArgs...)
	}

	panic(fmt.Sprintf("assert: %s: %v", message, err))
}

func format(msgAndArgs ...any) string {
	if len(msgAndArgs) == 1 {
		return fmt.Sprint(msgAndArgs[0])
	}

	format, ok := msgAndArgs[0].(string)
	if !ok {
		return fmt.Sprint(msgAndArgs...)
	}

	return fmt.Sprintf(format, msgAndArgs[1:]...)
}
