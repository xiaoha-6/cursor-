//go:build !windows

package deeplink

func RegisterCurrentExecutable(string) error {
	return nil
}
