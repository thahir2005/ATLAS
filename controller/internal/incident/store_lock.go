package incident

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func acquireStoreLock(path string) (*os.File, error) {
	if path == "" {
		return nil, fmt.Errorf("incident store path is required")
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("create incident store directory: %w", err)
	}

	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, fmt.Errorf("open incident store lock: %w", err)
	}
	if err := lock.Chmod(0600); err != nil {
		lock.Close()
		return nil, fmt.Errorf("set incident store lock permissions: %w", err)
	}

	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		lock.Close()
		return nil, fmt.Errorf("acquire incident store lock: %w", err)
	}

	return lock, nil
}

func releaseStoreLock(lock *os.File) error {
	if lock == nil {
		return nil
	}
	unlockErr := syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	closeErr := lock.Close()
	if unlockErr != nil {
		return unlockErr
	}
	return closeErr
}

func (m *Manager) lockAndReloadLocked() (func(), error) {
	if m.storePath == "" {
		return func() {}, nil
	}

	lock, err := acquireStoreLock(m.storePath)
	if err != nil {
		return nil, err
	}

	if err := m.reloadLocked(); err != nil {
		_ = releaseStoreLock(lock)
		return nil, err
	}

	return func() {
		_ = releaseStoreLock(lock)
	}, nil
}
