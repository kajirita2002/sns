# GRPCClient module

## Features

This module helps generating code to quickly initializing gRPC client for the defined Service in protocol buffer files.

## How to use

1. Add configuration to your proto messages and fields as needed:

```proto
import "codegengrpcclient/ext.proto";

service CodeBookService {
  option (codegen.grpcclient.service).enabled = true;

  rpc GetCodeBook(GetCodeBookRequest) returns (GetCodeBookResponse);
}
```

2. Enable the plugin in your buf.gen.yaml file:

```yaml
plugins:
  - local: ["go", "run", "../../../codegen"]
    out: ../../../protogo/codebook
    opt:
      - enable_codegen_modules=grpcclient # You can combine with other modules such as log and validation.
```

3. Use that client in your Go code:

```go
import (
  "github.com/kajirita2002/sns/go/pkg/grpc/grpcclient"
  "github.com/kajirita2002/sns/protogo/codebook/codebookgrpc"
)

client, err := codebookgrpc.NewCodeBookServiceSingleConnClient(
    ctx,
    cfg.CodebookServerGrpcClientAddress,
    grpcclient.WithTracing(k.Tracer()),
)
defer client.Close()
```

For detailed examples, please refer to the codebook service ([proto](/proto/codebook), [goservice](/goservice/codebook)).
