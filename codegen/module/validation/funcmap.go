package validation

import (
	"fmt"
	"strings"

	"github.com/kajirita2002/sns/codegen/common"
)

func RenderValidatorInitialization(fd *Field) string {
	switch fd.GoTypeWithoutPointer {
	case common.GoTypeInt, common.GoTypeInt32, common.GoTypeInt64, common.GoTypeFloat32, common.GoTypeFloat64:
		if fd.IsOptional {
			return fmt.Sprintf("validator.NewOptionalNumberValidator(m.%s)", fd.Name)
		}
		return fmt.Sprintf("validator.NewNumberValidator(m.%s)", fd.Name)
	case common.GoTypeString:
		if fd.IsOptional {
			return fmt.Sprintf("validator.NewOptionalStringValidator(m.%s)", fd.Name)
		}
		return fmt.Sprintf("validator.NewStringValidator(m.%s)", fd.Name)
	case common.GoTypeDuration:
		if fd.IsOptional {
			return fmt.Sprintf("validator.NewOptionalDurationValidator(m.%s)", fd.Name)
		}
		return fmt.Sprintf("validator.NewDurationValidator(m.%s)", fd.Name)
	}

	if fd.IsRepeated {
		return fmt.Sprintf("validator.NewSliceValidator(m.%s)", fd.Name)
	}

	return fmt.Sprintf("validator.NewAnyValidator(m.%s)", fd.Name)
}

func RenderValidatorFuncCalling(f string) string {
	if strings.HasSuffix(f, ")") {
		return f
	}
	return fmt.Sprintf("%s()", f)
}

func RenderFieldRuleExpression(msg Message, fd *Field, expr string) (string, error) {
	out, err := genGoCodeForExpression(expr)
	if err != nil {
		return "", err
	}

	return out, nil
}

func RenderMessageRuleExpression(msg Message, expr string) (string, error) {
	out, err := genGoCodeForExpression(expr)
	if err != nil {
		return "", err
	}

	return out, nil
}

func FieldHasValidationRule(fd *Field) bool {
	if len(fd.Option.ValidatorFuncs) > 0 {
		return true
	}
	if len(fd.Option.Rules) > 0 {
		return true
	}
	if fd.Option.Rule != nil {
		return true
	}
	return false
}
