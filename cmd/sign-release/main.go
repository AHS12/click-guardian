// sign-release is for the maintainer, and not part of the app. It signs the list that the
// app checks an update against. See docs/UPDATE_SIGNING.md. Windows asks for an
// administrator to run a program with "update" in its name, so this one has none.
//
//	go run ./cmd/sign-release --new-keys   makes the keys, once
//	go run ./cmd/sign-release 2.0.2        signs a release and adds the list to it
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"click-guardian/internal/update"
)

const (
	repository = "AHS12/click-guardian"
	publicKeys = "internal/update/keys.txt"
	mainKey    = "update-key.txt"
	spareKey   = "update-key-spare.txt"
)

func main() {
	home, _ := os.UserHomeDir()
	folder := flag.String("folder", filepath.Join(home, "click-guardian-signing"), "where the private keys are")
	newKeys := flag.Bool("new-keys", false, "make the keys")
	spare := flag.Bool("spare", false, "sign with the spare key")
	flag.Parse()

	var err error
	switch {
	case *newKeys && flag.NArg() == 0:
		err = makeKeys(*folder)
	case !*newKeys && flag.NArg() == 1:
		name := mainKey
		if *spare {
			name = spareKey
		}
		err = sign(strings.TrimPrefix(flag.Arg(0), "v"), filepath.Join(*folder, name))
	default:
		err = errors.New("give a version like 2.0.2, or --new-keys")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func makeKeys(folder string) error {
	if len(update.Keys()) > 0 {
		return fmt.Errorf("%s has keys already. With others, installed apps refuse to update", publicKeys)
	}
	public, err := os.OpenFile(publicKeys, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("run this from the repository's folder: %w", err)
	}
	defer public.Close()
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	for _, name := range []string{mainKey, spareKey} {
		if _, err := os.Stat(filepath.Join(folder, name)); err == nil {
			return fmt.Errorf("%s is in %s already", name, folder)
		}
	}
	for _, name := range []string{mainKey, spareKey} {
		pub, key, err := ed25519.GenerateKey(nil)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(folder, name), []byte(base64.StdEncoding.EncodeToString(key.Seed())+"\n"), 0o600); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(public, base64.StdEncoding.EncodeToString(pub)); err != nil {
			return err
		}
	}
	fmt.Printf("The private keys are in %s. Back both up, and never share them.\nThe public ones are in %s, which belongs in the repository.\n", folder, publicKeys)
	return nil
}

func sign(version, keyFile string) error {
	text, err := os.ReadFile(keyFile)
	if err != nil {
		return err
	}
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(text)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return fmt.Errorf("%s is not a key", keyFile)
	}
	key := ed25519.NewKeyFromSeed(seed)

	work, err := os.MkdirTemp("", "click-guardian-sign-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	tag := "v" + version
	sums := map[string]string{}
	for _, name := range update.Files(version) {
		if err := gh("release", "download", tag, "--pattern", name, "--dir", work); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if sums[name], err = sum(filepath.Join(work, name)); err != nil {
			return err
		}
	}
	list := update.SignList(version, sums, key)
	if _, err := update.ReadList(list, version, update.Keys()); err != nil {
		return fmt.Errorf("the app would refuse this key: %w", err)
	}
	path := filepath.Join(work, update.ListName(version))
	if err := os.WriteFile(path, list, 0o600); err != nil {
		return err
	}
	fmt.Print(string(list))
	if err := gh("release", "upload", tag, path, "--clobber"); err != nil {
		return err
	}
	fmt.Printf("Signed. The app can now update itself to %s.\n", version)
	return nil
}

func sum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	hash := sha256.New()
	_, err = io.Copy(hash, f)
	return hex.EncodeToString(hash.Sum(nil)), err
}

func gh(args ...string) error {
	cmd := exec.Command("gh", append(args, "--repo", repository)...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}
