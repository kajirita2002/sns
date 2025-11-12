package validation

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/cel-go/cel"
	pgs "github.com/lyft/protoc-gen-star/v2"
	exprpb "google.golang.org/genproto/googleapis/api/expr/v1alpha1"
)

var inlineFunctions = []cel.EnvOption{
	cel.Function("exist", cel.Overload(
		"exist",
		[]*cel.Type{cel.AnyType},
		cel.BoolType,
	)),
	cel.Function("not_exist", cel.Overload(
		"not_exist",
		[]*cel.Type{cel.AnyType},
		cel.BoolType,
	)),
	cel.Function("list_contain", cel.Overload(
		"list_contain",
		[]*cel.Type{cel.ListType(cel.AnyType), cel.AnyType},
		cel.BoolType,
	)),
	cel.Function("len", cel.Overload(
		"len",
		[]*cel.Type{cel.ListType(cel.AnyType)},
		cel.IntType,
	)),
}

func genGoCodeForExpression(expr string) (string, error) {
	ast, err := parseExpression(expr)
	if err != nil {
		return "", err
	}

	out, err := genGoCodeForAST(ast)
	if err != nil {
		return "", err
	}

	return out, nil
}

func parseExpression(expr string) (*cel.Ast, error) {
	opts := []cel.EnvOption{
		cel.Variable("message", cel.MapType(cel.StringType, cel.AnyType)),
	}
	opts = append(opts, inlineFunctions...)

	env, err := cel.NewEnv(opts...)
	if err != nil {
		return nil, fmt.Errorf("prepare CEL env: %w", err)
	}

	ast, issues := env.Parse(expr)
	if issues != nil && issues.Err() != nil {
		return nil, fmt.Errorf("parse expression: %w", issues.Err())
	}

	checked, issues := env.Check(ast)
	if issues != nil && issues.Err() != nil {
		return nil, fmt.Errorf("compile expression: %w", issues.Err())
	}

	if checked.OutputType() != cel.BoolType {
		return nil, fmt.Errorf("expected result type is bool, but got %v", checked.OutputType())
	}

	return checked, nil
}

func genGoCodeForAST(ast *cel.Ast) (string, error) {
	expr, err := cel.AstToParsedExpr(ast)
	if err != nil {
		return "", err
	}

	out, err := genGoCodeForExpr(expr.Expr)
	if err != nil {
		return "", err
	}

	return out, nil
}

func genGoCodeForExpr(expr *exprpb.Expr) (string, error) {
	switch e := expr.ExprKind.(type) {
	case *exprpb.Expr_CallExpr:
		return genGoCodeForExprCall(e)
	case *exprpb.Expr_SelectExpr:
		return genGoCodeForExprSelect(e)
	case *exprpb.Expr_IdentExpr:
		return genGoCodeForExprIdent(e)
	case *exprpb.Expr_ConstExpr:
		return genGoCodeForExprConst(e)
	}

	return "", nil
}

func genGoCodeForExprCall(expr *exprpb.Expr_CallExpr) (string, error) {
	args := make([]string, 0, len(expr.CallExpr.Args))
	for _, arg := range expr.CallExpr.Args {
		out, err := genGoCodeForExpr(arg)
		if err != nil {
			return "", err
		}
		args = append(args, out)
	}

	function := expr.CallExpr.Function

	op := strings.Trim(function, "_")
	switch op {
	case "==", "&&", "||", ">=", ">", "<=", "<", "+", "-", "*", "/", "%":
		return fmt.Sprintf("(%s)", strings.Join(args, " "+op+" ")), nil
	case "!":
		return fmt.Sprintf("(!%s)", args[0]), nil
	}

	if function == "exist" {
		return fmt.Sprintf("validator.Exist(%s)", args[0]), nil
	}
	if function == "not_exist" {
		return fmt.Sprintf("validator.NotExist(%s)", args[0]), nil
	}
	if function == "list_contain" {
		return fmt.Sprintf("validator.ListContain(%s)", strings.Join(args, ", ")), nil
	}
	if function == "len" {
		return fmt.Sprintf("len(%s)", args[0]), nil
	}

	out := fmt.Sprintf("%s(%s)", function, strings.Join(args, ", "))
	return out, nil
}

func genGoCodeForExprSelect(expr *exprpb.Expr_SelectExpr) (string, error) {
	out, err := genGoCodeForExpr(expr.SelectExpr.Operand)
	if err != nil {
		return "", err
	}

	field := expr.SelectExpr.Field
	fieldName := pgs.Name(field)

	return fmt.Sprintf("%s.%s", out, fieldName.UpperCamelCase()), nil
}

func genGoCodeForExprIdent(expr *exprpb.Expr_IdentExpr) (string, error) {
	name := expr.IdentExpr.Name
	if name == "message" {
		return "m", nil
	}

	return name, nil
}

func genGoCodeForExprConst(expr *exprpb.Expr_ConstExpr) (string, error) {
	switch e := expr.ConstExpr.ConstantKind.(type) {
	case *exprpb.Constant_BoolValue:
		return fmt.Sprintf("%t", e.BoolValue), nil
	case *exprpb.Constant_BytesValue:
		return fmt.Sprintf("%q", e.BytesValue), nil
	case *exprpb.Constant_DoubleValue:
		return fmt.Sprintf("%f", e.DoubleValue), nil
	case *exprpb.Constant_Int64Value:
		return fmt.Sprintf("%d", e.Int64Value), nil
	case *exprpb.Constant_Uint64Value:
		return fmt.Sprintf("%d", e.Uint64Value), nil
	case *exprpb.Constant_StringValue:
		return fmt.Sprintf("%q", e.StringValue), nil
	}

	return "", nil
}

func showAST(ast *cel.Ast) {
	expr, err := cel.AstToParsedExpr(ast)
	if err != nil {
		fmt.Println(err)
		return
	}

	data, err := json.MarshalIndent(expr, "", "  ")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(string(data))

	fmt.Println("")
}
