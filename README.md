# How to use this project template

---

- clone this repository:

  ```bash
  git clone https://github.com/ThareeqZiadRamadhan/Go-Initial-Setup-Template.git
  ```

- rename the folder from the git clone result, from `go-init-project` to `[your-project-folder-name]`
  <br>
- remove git remote for this repository:
  ```bash
  git remote rm origin
  ```
- link to your new github repository:

  ```bash
  git remote add origin [your github repository]
  ```

- Change the name of the old golang module to your module name in the `go.mod` file

  from:

  ```go
  module github.com/ThareeqZiadRamadhan/Go-Initial-Setup-Template.git

  go 1.25.1
  ```

  to

  ```go
  module [your golang project module name]

  go 1.25.1
  ```

- To check old import path, on Unix-based systems (Linux, macOS), you can use the grep command to find all references to the old module name:

  ```bash
  grep -r "github.com/ThareeqZiadRamadhan/Go-Initial-Setup-Template.git" .
  ```

- To automatically replace old import paths with the new module name, you can use the sed command:

  ```bash
  find . -type f -name "*.go" -exec sed -i 's/github.com\/ThareeqZiadRamadhan\/Go-Initial-Setup-Template.git/[your-project-module]/g' {} +
  ```

  replace [your-project-module] with your module name, example module name : `github.com/robert-self-secret/go-authentication.git` :

  ```bash
  find . -type f -name "*.go" -exec sed -i 's/github.com\/ThareeqZiadRamadhan\/Go-Initial-Setup-Template.git/github.com\/ThareeqZiadRamadhan\/my-awesome-project.git/g' {} +
  ```

- After updating all import paths, run the following command to tidy up the module dependencies:
  ```go
  go mod tidy
  ```

## Good luck and love you
