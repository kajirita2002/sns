# Model module

## Features

This module generates model structs and a collection of model functions for the specified Proto messages.
You can define what should be generated or customize the generated code to suit your needs.

The generated code looks like as below:

```go
type CodeBookFieldName string

const (
	CodeBook_Id        CodeBookFieldName = "Id"
	CodeBook_Email     CodeBookFieldName = "Email"
	CodeBook_CreatedAt CodeBookFieldName = "CreatedAt"
	CodeBook_UpdatedAt CodeBookFieldName = "UpdatedAt"
)

type CodeBook struct {
	Id        string
	Email     string
	CreatedAt int64
	UpdatedAt int64
}

type CodeBookList []*CodeBook

func (m *CodeBook) GetId() string {
	return m.Id
}

// ...

func (m *CodeBook) FieldNames() []string {
	return []string{
		"Id",
		"Email",
		"CreatedAt",
		"UpdatedAt",
	}
}

func (m *CodeBook) FieldValues() []any {
	return []any{
		m.Id,
		m.Email,
		m.CreatedAt,
		m.UpdatedAt,
	}
}

func (m *CodeBook) Map() map[string]any {
	return map[string]any{
		"Id":        m.Id,
		"Email":     m.Email,
		"CreatedAt": m.CreatedAt,
		"UpdatedAt": m.UpdatedAt,
	}
}

func (m *CodeBook) MapWithFields(fs ...CodeBookFieldName) map[string]any {
	out := make(map[string]any, len(fs))

	for _, f := range fs {
		switch f {
		case CodeBook_Id:
			out["Id"] = m.Id
		case CodeBook_Email:
			out["Email"] = m.Email
		case CodeBook_CreatedAt:
			out["CreatedAt"] = m.CreatedAt
		case CodeBook_UpdatedAt:
			out["UpdatedAt"] = m.UpdatedAt
		}
	}

	return out
}
```

## How to use

1. Add configuration to your proto messages and fields as needed:

```proto
import "codegenmodel/ext.proto";

message CodeBook {
  option (codegen.model.message) = {
    enabled: true,
    getter_enabled: true,
    json_tag_enabled: true
  };

  string id = 1 [
    (codegen.model.field).json_tag = "Id",
  ];

  string email = 2 [
    (codegen.model.field).bson_tag = "email",
  ];

  int64 created_at = 3;
  int64 updated_at = 4;
}
```

2. Enable the plugin in your buf.gen.yaml file:

```yaml
plugins:
  - local: ["go", "run", "../../../codegen"]
    out: ../../../protogo/codebook
    opt:
      - enable_codegen_modules=model
```

For detailed examples, please refer to the codebook service ([proto](/proto/codebook), [goservice](/goservice/codebook)).
