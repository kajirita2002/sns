# Config module

## Features

This module allows you to define application configurations using Protocol Buffer files and generates code to load the configurations into your application.
The configuration can be loaded from environment variables or a specified file.

It also supports structured configurations, enabling you to specify default values for each field as needed.

This module can be used alongside other modules, such as [validation](/codegen/module/validation), [log](/codegen/module/log) to validate configuration data.

## How to use

1. Add configuration to your proto messages and fields as needed:
  
    e.g. [proto/codebook/codebookconfig/workerconfig.proto](https://github.com/kajirita2002/sns/protogoblob/main/proto/codebook/codebookconfig/workerconfig.proto#L12-L37)

    ```proto
    message WorkerConfig {
      option (codegen.config.message) = {
        enabled: true,
        usage_guide_enabled: true,
        env_prefix: "ABM_"
      };

      int32 max_concurrent_jobs = 1 [
        (codegen.config.field).default = "10",
        (codegen.validation.field)     = {
          validator_funcs: [ "Range(1, 100)" ]
        },
        (codegen.log.field).loggable = true
      ];

      baseconfig.GRPCClientConnConfig grpc_client_conn = 10 [
        (codegen.log.field).loggable = true
      ];

      string codebook_server_grpc_client_address = 11 [
        (codegen.validation.field) = {
          validator_funcs: [ "NotEmpty" ]
        },
        (codegen.log.field).loggable = true
      ];
    }
    ```

2. Enable the plugin in your buf.gen.yaml file and run `make generate-proto` to generate code

    ```yaml
    plugins:
      - local: ["go", "run", "../../../codegen"]
        out: ../../../protogo
        opt:
          - enable_codegen_modules=config;log;validation
    ```

3. Load your configuration inside your service code

    ```golang
    cfg := codebookconfig.NewWorkerConfig()

    configloader.Load(ctx, cfg,
      configloader.WithFile("config.yaml"),
      configloader.WithEnv("ABM_"),
    )
    ```

4. Specify configuration data in your Kubernetes manifests or local environment

    You can use YAML file
    ```yaml
    maxConcurentJobs: 50
    grpcClientConn:
      dialTimeout: 10s
      waitForReady: true
    codebookServerGrpcClientAddress: "codebook.default.svc.cluster.local"
    ```
    or environment variables
    ```console
    ABM_MAX_CONCURENT_JOBS=50
    ABM_GRPC_CLIENT_CONN_DIAL_TIMEOUT=10s
    ABM_GRPC_CLIENT_CONN_WAIT_FOR_READY="true"
    ABM_CODEBOOK_SERVER_GRPC_CLIENT_ADDRESS="codebook.default.svc.cluster.local"
    ```

To help prevent configuration mistakes, this tool automatically generates documentation that guides users on how to properly configure their settings.

```text
********** USAGE **********

1. Loading configuration

Use gopkg/configloader package to load configuration into WorkerConfig struct.
For example:

	cfg := codebookconfig.NewWorkerConfig()
	configloader.Load(ctx, cfg,
	    configloader.WithFile("config.yaml"),
	    configloader.WithEnv("ABM_"),
	)

2. Specifying configuration

There are two ways to set configuration:
- Environment variables
- YAML file

If you prefer using environment variables,
below is the full list of environment variables available for configuring the WorkerConfig struct:

ABM_MAX_CONCURENT_JOBS
ABM_GRPC_CLIENT_CONN_DIAL_TIMEOUT
ABM_GRPC_CLIENT_CONN_CONNECT_BACKOFF_MAX_DELAY
ABM_GRPC_CLIENT_CONN_KEEPALIVE_TIME
ABM_GRPC_CLIENT_CONN_KEEPALIVE_TIMEOUT
ABM_GRPC_CLIENT_CONN_KEEPALIVE_PERMIT_WITHOUT_STREAM
ABM_GRPC_CLIENT_CONN_WAIT_FOR_READY
ABM_CODEBOOK_SERVER_GRPC_CLIENT_ADDRESS

If you prefer using a YAML file,
below is the full list of fields available for configuring the WorkerConfig struct:

maxConcurentJobs: int32
grpcClientConn:
	dialTimeout: duration
	connectBackoffMaxDelay: duration
	keepaliveTime: duration
	keepaliveTimeout: duration
	keepalivePermitWithoutStream: bool
	waitForReady: bool
codebookServerGrpcClientAddress: string

*************************
```

For detailed examples, please refer to the codebook service ([proto](/proto/codebook), [goservice](/goservice/codebook)).
