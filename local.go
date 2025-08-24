// Package localenv provides utilities for setting up local development environments,
// including directory creation, environment variable management, and callback registration.
package localenv

import (
	"errors"
	"os"
)

var (
	/* default - no logger is set */
	isLoggerSet = false
	/* default - no callbacks are ran */
	callBackList []func()
	/* default - cwd is considered root */
	rootDirPath string = "."
)

// Setup initializes the local environment by creating directories, setting environment variables,
// and running registered callbacks. It validates the setup and returns an error if any step fails.
func Setup(dirsToCreate, envVariablesToSet map[string]string) error {
	/* this will be created explicitly if it does not exist */
	if rootDirPath != "." {
		if err := os.Mkdir(rootDirPath, os.ModePerm); err != nil {
			return err
		}
	}

	/* execute functions registered as callbacks. do this here as it may contain some dependencies */
	for _, fn := range callBackList {
		fn()
	}

	if err := setPathEnvVariables(envVariablesToSet); err != nil {
		return err
	}
	if err := createChildDirs(dirsToCreate); err != nil {
		return err
	}

	if err := checkEnvVariablesSetup(envVariablesToSet); err != nil {
		return err
	}
	if err := checkLocalEnvSetup(dirsToCreate); err != nil {
		return err
	}

	return nil
}

// SetRootDirectoryPath sets the root directory path for environment setup operations.
func SetRootDirectoryPath(path string) {
	rootDirPath = path
}

// GetRootDirectoryPath returns the current root directory path used for environment setup.
func GetRootDirectoryPath() string {
	return rootDirPath
}

// RegisterCallbacks registers a list of callback functions to be executed during setup.
func RegisterCallbacks(callBacks []func()) {
	callBackList = callBacks
}

// SetLogger is a placeholder for future logger support. Currently returns an error.
func SetLogger() error {
	return errors.New("not yet supported")
}

// setPathEnvVariables sets the provided environment variables. Returns an error if any variable cannot be set.
func setPathEnvVariables(envVariablesToSet map[string]string) error {
	for key, value := range envVariablesToSet {
		if err := os.Setenv(key, value); err != nil {
			return errors.New("could not set environment variable")
		}
	}

	return nil
}

// createChildDirs creates the specified directories under the root directory. Returns an error if creation fails.
func createChildDirs(dirsToCreate map[string]string) error {
	for dir, _ := range dirsToCreate {
		dirPath := rootDirPath + "/" + dir
		if err := os.Mkdir(dirPath, os.ModePerm); err != nil {
			return errors.New("could not create folder in the local cache")
		}
	}

	return nil
}

// checkEnvVariablesSetup verifies that the environment variables are set to the expected values.
// Returns an error if any variable is not set correctly.
func checkEnvVariablesSetup(envVariablesToSet map[string]string) error {
	for key, value := range envVariablesToSet {
		if val := os.Getenv(key); val != value {
			return errors.New("env variable was not set")
		}
	}

	return nil
}

// checkLocalEnvSetup checks that the specified directories exist under the root directory.
// Returns an error if any directory is missing.
func checkLocalEnvSetup(dirsToCreate map[string]string) error {
	for dir, _ := range dirsToCreate {
		if dirPath := rootDirPath + "/" + dir; !doesEntityExist(dirPath) {
			return errors.New("entity was not created")
		}
	}

	return nil
}

// doesEntityExist returns true if the specified path exists (file or directory), false otherwise.
func doesEntityExist(path string) bool {
	/* entity is defined as either dir/file */
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return false
		}
	}
	return true
}
