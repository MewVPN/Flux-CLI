package remote

import "fmt"

func VerifySystemd(exec Executor) error {
	_, _, err := exec.Run("which systemctl")
	if err != nil {
		return fmt.Errorf("systemd not found")
	}
	return nil
}
