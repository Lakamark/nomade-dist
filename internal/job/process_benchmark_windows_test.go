package job

import (
	"context"
	"os/exec"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// BenchmarkGitExecution compares standard Git execution
// with Windows Job Object process management.
func BenchmarkGitExecution(b *testing.B) {
	ctx := context.Background()

	b.Run("Standard", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			cmd := exec.CommandContext(
				ctx,
				"git",
				"--version",
			)

			if _, err := cmd.Output(); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("JobObject", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			cmd := exec.CommandContext(
				ctx,
				"git",
				"--version",
			)

			cmd.WaitDelay = 500 * time.Millisecond

			if _, err := Output(ctx, cmd); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkWindowsThreadSnapshot measures the cost of
// enumerating system threads during Git process startup.
func BenchmarkWindowsThreadSnapshot(b *testing.B) {
	b.ReportAllocs()

	for b.Loop() {
		snapshot, err := windows.CreateToolhelp32Snapshot(
			windows.TH32CS_SNAPTHREAD,
			0,
		)
		if err != nil {
			b.Fatal(err)
		}

		var entry windows.ThreadEntry32

		entry.Size = uint32(unsafe.Sizeof(entry))

		err = windows.Thread32First(snapshot, &entry)

		for err == nil {
			entry.Size = uint32(unsafe.Sizeof(entry))

			err = windows.Thread32Next(snapshot, &entry)
		}

		if closeErr := windows.CloseHandle(snapshot); closeErr != nil {
			b.Fatal(closeErr)
		}

		if err != windows.ERROR_NO_MORE_FILES {
			b.Fatal(err)
		}
	}
}

// BenchmarkWindowsJobLifecycle measures job creation,
// configuration and handle cleanup without starting Git.
func BenchmarkWindowsJobLifecycle(b *testing.B) {
	b.ReportAllocs()

	for b.Loop() {
		job, err := newProcessJob()
		if err != nil {
			b.Fatal(err)
		}

		if err := job.close(); err != nil {
			b.Fatal(err)
		}
	}
}
