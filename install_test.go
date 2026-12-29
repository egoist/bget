package bget

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestInstallBin(t *testing.T) {
	src := filepath.Join(t.TempDir(), "download")
	if err := ioutil.WriteFile(src, []byte("binary contents"), 0600); err != nil {
		t.Fatal(err)
	}
	// The checkout and the system temporary directory can be on different devices.
	dir, err := ioutil.TempDir(".", "install-test-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if err := InstallBin(src, "tool", dir); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, "tool")
	contents, err := ioutil.ReadFile(dest)
	if err != nil || string(contents) != "binary contents" {
		t.Fatalf("installed contents = %q, err = %v", contents, err)
	}
	info, err := os.Stat(dest)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0755 {
		t.Errorf("mode = %o, want 0755", info.Mode().Perm())
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Errorf("source still present: %v", err)
	}
}

func TestCopyBinPreservesDestinationOnFailure(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "tool")
	if err := ioutil.WriteFile(dest, []byte("original"), 0755); err != nil {
		t.Fatal(err)
	}
	// Reading a directory as a binary fails after the staging file is created.
	if err := copyBin(dir, dest); err == nil {
		t.Fatal("copying a directory succeeded")
	}
	contents, err := ioutil.ReadFile(dest)
	if err != nil || string(contents) != "original" {
		t.Fatalf("destination = %q, err = %v", contents, err)
	}
	files, err := ioutil.ReadDir(dir)
	if err != nil || len(files) != 1 {
		t.Fatalf("unexpected files after failed copy: %v, %v", files, err)
	}
}
