# Log module

## Features

This module generates functions for messages to conform to the [LogFielder](/gopkg/log/logger.go) interface.
Using this module, you can control how fields are logged — whether with their raw message, masked for sensitive data, or excluded from logging entirely.

The generated code looks like as below:
```go
import (
	"github.com/kajirita2002/sns/go/pkg/log"
)

func (m *Foo) LogFields() []log.Field {
	return []log.Field{
		log.String("Id", m.Id),
		log.String("Email", "*****"),
		// Skip log for CreatedAt field.
		// Skip log for UpdatedAt field.
	}
}
```

## How to use

1. Add configuration to your proto messages and fields as needed:

```proto
import "codegenlog/ext.proto";

message Foo {
  string id = 1 [
    (codegen.log.field).loggable   = true
  ];

  string email = 2 [
    (codegen.log.field).loggable_with_mask = true
  ];

  int64 created_at = 3;
}
```

2. Enable the plugin in your buf.gen.yaml file:

```yaml
plugins:
  - local: ["go", "run", "../../../codegen"]
    out: ../../../protogo/codebook
    opt:
      - enable_codegen_modules=log
```

For detailed examples, please refer to the codebook service ([proto](/proto/codebook), [goservice](/goservice/codebook)).
