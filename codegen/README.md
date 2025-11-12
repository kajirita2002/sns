# Codegen

Codegen provides a collection of modules for generating code in our monorepo.
Currently, we primarily use Protocol Buffers as the specification input for our codegen modules.
However, support for other configuration languages, such as YAML or [CUE](https://cuelang.org/), is also under consideration.

You can select any combination of codegen modules to use for your services.
Below is the list of supported modules:

- [model](/codegen/module/model/README.md)
- [log](/codegen/module/log/README.md)
- [config](/codegen/module/config/README.md)
- [validation](/codegen/module/validation/README.md)
- [grpcclient](/codegen/module/grpcclient/README.md)

For more details about each module, please refer to the README file inside each module’s directory.

## Basic Usage

To use the codegen modules, you need to define which modules you want to use in your `buf.gen.yaml` file and run `buf generate`.

```yaml
plugins:
  - local: ["go", "run", "../../../codegen"]
    out: ../../../protogo/codebook
    opt:
      - enable_codegen_modules=config;log;model;validation
```

You can specify the output path that is relative to the out of `buf.gen.yaml` file by using the `codegen_output_path` option.

```yaml
plugins:
  - local: ["go", "run", "../../../codegen"]
    out: ../../../protogo/codebook
    opt:
      - enable_codegen_modules=config;log;model;validation
      - codegen_output_path=some/path
```
