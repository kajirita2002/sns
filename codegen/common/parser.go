package common

import (
	pgs "github.com/lyft/protoc-gen-star/v2"
	pgsgo "github.com/lyft/protoc-gen-star/v2/lang/go"
	"google.golang.org/protobuf/runtime/protoimpl"
)

func ParseProtoMessage[MO any, FO any](ctx pgsgo.Context, m *pgs.ModuleBase, pm pgs.Message, msgExt, fdExt *protoimpl.ExtensionInfo) ProtoMessage[MO, FO] {
	var (
		fields = pm.Fields()
		msg    = ProtoMessage[MO, FO]{
			Name:               pm.Name().String(),
			LowerCamelName:     pm.Name().LowerCamelCase().String(),
			LowerSnakeName:     pm.Name().LowerSnakeCase().String(),
			ScreamingSnakeName: pm.Name().ScreamingSnakeCase().String(),
			Fields:             make([]*ProtoField[MO, FO], 0, len(fields)),
		}
	)

	_, err := pm.Extension(msgExt, &msg.Option)
	m.CheckErr(err, "unable to read option from message")

	travelField := func(fd pgs.Field) {
		m.Push(fd.Name().String())
		defer m.Pop()

		var (
			fdName = ctx.Name(fd).String()
			fdType = ctx.Type(fd)
			goType = DetermineGoType(fdType, fd.HasOptionalKeyword())
			fdNode = ctx.Name(fd)
			field  = &ProtoField[MO, FO]{
				Name:                 fdName,
				LowerCamelName:       fdNode.LowerCamelCase().String(),
				LowerSnakeName:       fdNode.LowerSnakeCase().String(),
				ScreamingSnakeName:   fdNode.ScreamingSnakeCase().String(),
				Type:                 fdType.String(),
				GoType:               goType,
				GoTypeWithoutPointer: goType.WithoutPointer(),
				IsNumber:             goType.IsNumber(),
				IsMessage:            goType.IsStruct(),
				IsOptional:           fd.HasOptionalKeyword(),
				IsRepeated:           goType.IsSlice(),
			}
		)

		if field.IsRepeated {
			elementGoType := DetermineGoType(fdType.Element(), false)
			if elementGoType.IsStruct() {
				field.ElementIsMessage = true
			}
		}

		if em := fd.Type().Embed(); em != nil {
			msg := ParseProtoMessage[MO, FO](ctx, m, em, msgExt, fdExt)
			field.EmbedMessage = &msg
		}

		_, err = fd.Extension(fdExt, &field.Option)
		m.CheckErr(err, "unable to read option from field")

		msg.Fields = append(msg.Fields, field)
	}
	for _, fd := range fields {
		travelField(fd)
	}

	return msg
}

func ParseProtoService[SO any](ctx pgsgo.Context, m *pgs.ModuleBase, s pgs.Service, svcExt *protoimpl.ExtensionInfo) ProtoService[SO] {
	svc := ProtoService[SO]{
		Name:                   s.Name().String(),
		LowerCamelCaseName:     s.Name().LowerCamelCase().String(),
		LowerSnakeCaseName:     s.Name().LowerSnakeCase().String(),
		ScreamingSnakeCaseName: s.Name().ScreamingSnakeCase().String(),
	}

	for _, m := range s.Methods() {
		svc.Methods = append(svc.Methods, &ProtoMethod{
			Name: m.Name().String(),
		})
	}

	_, err := s.Extension(svcExt, &svc.Option)
	m.CheckErr(err, "unable to read option from service")

	return svc
}
