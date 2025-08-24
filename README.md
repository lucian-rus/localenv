# localenv

`localenv` is a Go package that provides utilities for setting up local development environments. It helps with:

- creating directories for your project
- managing environment variables
- registering and running setup callbacks

## Features
- initialize a local environment with custom directories and environment variables
- register callback functions to run during setup
- easily set and get the root directory for your environment

## Usage Example
```go
import "github.com/yourusername/localenv"

func main() {
    dirs := map[string]string{"cache": "", "data": ""}
    envs := map[string]string{"APP_ENV": "development"}
    localenv.SetRootDirectoryPath("/tmp/myproject")
    localenv.RegisterCallbacks([]func(){func(){ /* custom setup */ }})
    err := localenv.Setup(dirs, envs)
    if err != nil {
        // handle error
    }
}
```

## License
This project is licensed under the Unlicense. See [LICENSE](LICENSE) for details.
