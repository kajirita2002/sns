package postgres

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/kajirita2002/sns/go/pkg/errcode"
)

var ErrNotPointer = fmt.Errorf("postgres: dst not a pointer") //nolint:perfsprint

var ErrNoCorrespondingField = fmt.Errorf("postgres: struct doesn't have corresponding row field") //nolint:perfsprint

func rowToAddrOfStructByName[T any](row pgx.CollectableRow) (*T, error) {
	var value T
	err := row.Scan(&namedStructRowScanner{ptrToStruct: &value})
	return &value, errcode.New(err)
}

type namedStructRowScanner struct {
	ptrToStruct any
}

func (rs *namedStructRowScanner) ScanRow(rows pgx.Rows) error {
	dst := rs.ptrToStruct
	dstValue := reflect.ValueOf(dst)
	if dstValue.Kind() != reflect.Ptr {
		return ErrNotPointer
	}

	dstElemValue := dstValue.Elem()
	scanTargets, err := rs.appendScanTargets(dstElemValue, nil, rows.FieldDescriptions())
	if err != nil {
		return errcode.New(err)
	}

	for i, t := range scanTargets {
		if t == nil {
			return fmt.Errorf("%w: %s", ErrNoCorrespondingField, rows.FieldDescriptions()[i].Name)
		}
	}

	return rows.Scan(scanTargets...)
}

func fieldPosByName(fldDescs []pgconn.FieldDescription, field string) int {
	for i, desc := range fldDescs {
		if strings.EqualFold(desc.Name, field) {
			return i
		}
	}
	return -1
}

func (rs *namedStructRowScanner) appendScanTargets(dstElemValue reflect.Value, scanTargets []any, fldDescs []pgconn.FieldDescription) ([]any, error) {
	var err error
	dstElemType := dstElemValue.Type()

	if scanTargets == nil {
		scanTargets = make([]any, len(fldDescs))
	}

	for i := range dstElemType.NumField() {
		sf := dstElemType.Field(i)
		if sf.PkgPath != "" && !sf.Anonymous {
			// Field is unexported, skip it.
			continue
		}
		// Handle anoymous struct embedding, but do not try to handle embedded pointers.
		if sf.Anonymous && sf.Type.Kind() == reflect.Struct {
			scanTargets, err = rs.appendScanTargets(dstElemValue.Field(i), scanTargets, fldDescs)
			if err != nil {
				return nil, errcode.New(err)
			}
		} else {
			fpos := fieldPosByName(fldDescs, sf.Name)
			if fpos == -1 || fpos >= len(scanTargets) {
				continue
			}
			scanTargets[fpos] = dstElemValue.Field(i).Addr().Interface()
		}
	}
	return scanTargets, errcode.New(err)
}
