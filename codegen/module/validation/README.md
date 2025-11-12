# Validation module

## Description

This module allows you to define validation rules for messages and fields directly in your Protocol Buffer files.
It automatically generates the necessary code to validate the messages.

There are two ways to define validation rules for a field: using a list of [validator](/gopkg/validator/) functions or a list of CEL expressions.

- Example using [validator](/gopkg/validator/) functions:

    ```proto
    message ServerConfig {
    option (codegen.validation.message) = {
        enabled: true,
    };

    string address = 1 [
        (codegen.validation.field) = {
            validator_funcs: [ "IsHTTPURL", "LenRange(10, 255)" ]
        },
        (codegen.log.field).loggable = true
    ];
    }
    ```

- Example using CEL expressions:

    ```proto
    message ServerConfig {
    option (codegen.validation.message) = {
        enabled: true,
    };

    int32 database_port = 2 [
        (codegen.validation.field).rule = {
            expr: "message.database_port < 65536 && message.database_port > 0",
            error_on_false: "database_port must be between 1 and 65535"
        },
        (codegen.log.field).loggable = true
    ];
    }
    ```

- Validation rules can also be defined across multiple fields using message-level options:

    ```proto
    message ServerConfig {
    option (codegen.validation.message) = {
        enabled: true,
        rule: {
            expr: "message.max_idle_conns_per_host <= message.max_idle_conns",
            error_on_false: "max_idle_conns_per_host must be less than or equal to max_idle_conns"
        }
    };

    string address = 1 [
        (codegen.validation.field) = {
            validator_funcs: [ "IsHTTPURL", "LenRange(10, 255)" ]
        },
        (codegen.log.field).loggable = true
    ];
    }
    ```

For detailed examples, please refer to the codebook service ([proto](/proto/codebook), [goservice](/goservice/codebook)).
