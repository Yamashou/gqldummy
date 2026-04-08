package main

import (
	"strings"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/graphql-go/graphql"
	goast "github.com/graphql-go/graphql/language/ast"
	"github.com/vektah/gqlparser/v2/ast"
)

func isBuiltinType(name string) bool {
	switch name {
	case "String", "Int", "Float", "Boolean", "ID":
		return true
	}
	return strings.HasPrefix(name, "__")
}

type schemaBuilder struct {
	astSchema      *ast.Schema
	objectTypes    map[string]*graphql.Object
	enumTypes      map[string]*graphql.Enum
	inputTypes     map[string]*graphql.InputObject
	unionTypes     map[string]*graphql.Union
	interfaceTypes map[string]*graphql.Interface
	scalarTypes    map[string]*graphql.Scalar
	listSize       int
}

func newSchemaBuilder(astSchema *ast.Schema, listSize int) *schemaBuilder {
	return &schemaBuilder{
		astSchema:      astSchema,
		objectTypes:    make(map[string]*graphql.Object),
		enumTypes:      make(map[string]*graphql.Enum),
		inputTypes:     make(map[string]*graphql.InputObject),
		unionTypes:     make(map[string]*graphql.Union),
		interfaceTypes: make(map[string]*graphql.Interface),
		scalarTypes:    make(map[string]*graphql.Scalar),
		listSize:       listSize,
	}
}

func (builder *schemaBuilder) build() (*graphql.Schema, error) {
	for _, definition := range builder.astSchema.Types {
		if definition.BuiltIn || isBuiltinType(definition.Name) {
			continue
		}
		builder.ensureType(definition)
	}

	schemaConfig := graphql.SchemaConfig{
		Directives: append(
			[]*graphql.Directive{graphql.IncludeDirective, graphql.SkipDirective},
			buildDummyDirectives()...,
		),
	}
	if queryDefinition := builder.astSchema.Query; queryDefinition != nil {
		schemaConfig.Query = builder.objectTypes[queryDefinition.Name]
	}
	if mutationDefinition := builder.astSchema.Mutation; mutationDefinition != nil {
		schemaConfig.Mutation = builder.objectTypes[mutationDefinition.Name]
	}

	executableSchema, err := graphql.NewSchema(schemaConfig)
	if err != nil {
		return nil, err
	}
	return &executableSchema, nil
}

func (builder *schemaBuilder) ensureType(definition *ast.Definition) {
	switch definition.Kind {
	case ast.Object:
		builder.getOrBuildObject(definition.Name)
	case ast.Enum:
		builder.getOrBuildEnum(definition.Name)
	case ast.InputObject:
		builder.getOrBuildInputObject(definition.Name)
	case ast.Interface:
		builder.getOrBuildInterface(definition.Name)
	case ast.Union:
		builder.getOrBuildUnion(definition.Name)
	case ast.Scalar:
		builder.getOrBuildScalar(definition.Name)
	}
}

// --- Object ---

func (builder *schemaBuilder) getOrBuildObject(name string) *graphql.Object {
	if objectType, ok := builder.objectTypes[name]; ok {
		return objectType
	}

	definition := builder.astSchema.Types[name]
	if definition == nil {
		return nil
	}

	objectType := graphql.NewObject(graphql.ObjectConfig{
		Name:        definition.Name,
		Description: definition.Description,
		Fields: graphql.FieldsThunk(func() graphql.Fields {
			return builder.buildObjectFields(definition)
		}),
		Interfaces: graphql.InterfacesThunk(func() []*graphql.Interface {
			interfaces := make([]*graphql.Interface, 0, len(definition.Interfaces))
			for _, interfaceName := range definition.Interfaces {
				if interfaceType := builder.getOrBuildInterface(interfaceName); interfaceType != nil {
					interfaces = append(interfaces, interfaceType)
				}
			}
			return interfaces
		}),
	})

	builder.objectTypes[name] = objectType
	return objectType
}

func (builder *schemaBuilder) buildObjectFields(definition *ast.Definition) graphql.Fields {
	fields := graphql.Fields{}
	for _, fieldDefinition := range definition.Fields {
		if strings.HasPrefix(fieldDefinition.Name, "__") {
			continue
		}
		capturedField := fieldDefinition
		fields[capturedField.Name] = &graphql.Field{
			Name:        capturedField.Name,
			Type:        builder.convertOutputType(capturedField.Type),
			Description: capturedField.Description,
			Args:        builder.buildArguments(capturedField.Arguments),
			Resolve: func(params graphql.ResolveParams) (interface{}, error) {
				var queryDirectives []*goast.Directive
				if len(params.Info.FieldASTs) > 0 {
					queryDirectives = params.Info.FieldASTs[0].Directives
				}
				return builder.resolveFieldValue(capturedField, queryDirectives), nil
			},
		}
	}
	return fields
}

// --- Enum ---

func (builder *schemaBuilder) getOrBuildEnum(name string) *graphql.Enum {
	if enumType, ok := builder.enumTypes[name]; ok {
		return enumType
	}

	definition := builder.astSchema.Types[name]
	if definition == nil {
		return nil
	}

	enumValues := graphql.EnumValueConfigMap{}
	for _, enumValue := range definition.EnumValues {
		enumValues[enumValue.Name] = &graphql.EnumValueConfig{
			Value:       enumValue.Name,
			Description: enumValue.Description,
		}
	}

	enumType := graphql.NewEnum(graphql.EnumConfig{
		Name:        definition.Name,
		Description: definition.Description,
		Values:      enumValues,
	})

	builder.enumTypes[name] = enumType
	return enumType
}

// --- InputObject ---

func (builder *schemaBuilder) getOrBuildInputObject(name string) *graphql.InputObject {
	if inputType, ok := builder.inputTypes[name]; ok {
		return inputType
	}

	definition := builder.astSchema.Types[name]
	if definition == nil {
		return nil
	}

	inputType := graphql.NewInputObject(graphql.InputObjectConfig{
		Name:        definition.Name,
		Description: definition.Description,
		Fields: graphql.InputObjectConfigFieldMapThunk(func() graphql.InputObjectConfigFieldMap {
			fieldMap := graphql.InputObjectConfigFieldMap{}
			for _, fieldDefinition := range definition.Fields {
				fieldMap[fieldDefinition.Name] = &graphql.InputObjectFieldConfig{
					Type:        builder.convertInputType(fieldDefinition.Type),
					Description: fieldDefinition.Description,
				}
			}
			return fieldMap
		}),
	})

	builder.inputTypes[name] = inputType
	return inputType
}

// --- Interface ---

func (builder *schemaBuilder) getOrBuildInterface(name string) *graphql.Interface {
	if interfaceType, ok := builder.interfaceTypes[name]; ok {
		return interfaceType
	}

	definition := builder.astSchema.Types[name]
	if definition == nil {
		return nil
	}

	interfaceType := graphql.NewInterface(graphql.InterfaceConfig{
		Name:        definition.Name,
		Description: definition.Description,
		Fields: graphql.FieldsThunk(func() graphql.Fields {
			return builder.buildObjectFields(definition)
		}),
		ResolveType: func(params graphql.ResolveTypeParams) *graphql.Object {
			if valueMap, ok := params.Value.(map[string]interface{}); ok {
				if typeName, ok := valueMap["__typename"].(string); ok {
					return builder.objectTypes[typeName]
				}
			}
			return nil
		},
	})

	builder.interfaceTypes[name] = interfaceType
	return interfaceType
}

// --- Union ---

func (builder *schemaBuilder) getOrBuildUnion(name string) *graphql.Union {
	if unionType, ok := builder.unionTypes[name]; ok {
		return unionType
	}

	definition := builder.astSchema.Types[name]
	if definition == nil {
		return nil
	}

	memberTypes := make([]*graphql.Object, 0, len(definition.Types))
	for _, memberTypeName := range definition.Types {
		if objectType := builder.getOrBuildObject(memberTypeName); objectType != nil {
			memberTypes = append(memberTypes, objectType)
		}
	}

	unionType := graphql.NewUnion(graphql.UnionConfig{
		Name:        definition.Name,
		Description: definition.Description,
		Types:       memberTypes,
		ResolveType: func(params graphql.ResolveTypeParams) *graphql.Object {
			if valueMap, ok := params.Value.(map[string]interface{}); ok {
				if typeName, ok := valueMap["__typename"].(string); ok {
					return builder.objectTypes[typeName]
				}
			}
			return nil
		},
	})

	builder.unionTypes[name] = unionType
	return unionType
}

// --- Scalar ---

func (builder *schemaBuilder) getOrBuildScalar(name string) *graphql.Scalar {
	if scalarType, ok := builder.scalarTypes[name]; ok {
		return scalarType
	}

	scalarType := graphql.NewScalar(graphql.ScalarConfig{
		Name: name,
		Serialize: func(value interface{}) interface{} {
			return value
		},
		ParseValue: func(value interface{}) interface{} {
			return value
		},
		ParseLiteral: func(valueAST goast.Value) interface{} {
			return valueAST.GetValue()
		},
	})

	builder.scalarTypes[name] = scalarType
	return scalarType
}

// --- Type conversion ---

func (builder *schemaBuilder) convertOutputType(astType *ast.Type) graphql.Output {
	if astType == nil {
		return graphql.String
	}

	var outputType graphql.Output
	if astType.Elem != nil {
		outputType = graphql.NewList(builder.convertOutputType(astType.Elem))
	} else {
		outputType = builder.resolveNamedOutputType(astType.NamedType)
	}

	if astType.NonNull {
		outputType = graphql.NewNonNull(outputType)
	}
	return outputType
}

func (builder *schemaBuilder) resolveNamedOutputType(name string) graphql.Output {
	switch name {
	case "String":
		return graphql.String
	case "Int":
		return graphql.Int
	case "Float":
		return graphql.Float
	case "Boolean":
		return graphql.Boolean
	case "ID":
		return graphql.ID
	}

	if objectType, ok := builder.objectTypes[name]; ok {
		return objectType
	}
	if enumType, ok := builder.enumTypes[name]; ok {
		return enumType
	}
	if unionType, ok := builder.unionTypes[name]; ok {
		return unionType
	}
	if interfaceType, ok := builder.interfaceTypes[name]; ok {
		return interfaceType
	}
	if scalarType, ok := builder.scalarTypes[name]; ok {
		return scalarType
	}

	definition := builder.astSchema.Types[name]
	if definition == nil {
		return builder.getOrBuildScalar(name)
	}

	switch definition.Kind {
	case ast.Object:
		return builder.getOrBuildObject(name)
	case ast.Enum:
		return builder.getOrBuildEnum(name)
	case ast.Union:
		return builder.getOrBuildUnion(name)
	case ast.Interface:
		return builder.getOrBuildInterface(name)
	default:
		return builder.getOrBuildScalar(name)
	}
}

func (builder *schemaBuilder) convertInputType(astType *ast.Type) graphql.Input {
	if astType == nil {
		return graphql.String
	}

	var inputType graphql.Input
	if astType.Elem != nil {
		inputType = graphql.NewList(builder.convertInputType(astType.Elem))
	} else {
		inputType = builder.resolveNamedInputType(astType.NamedType)
	}

	if astType.NonNull {
		inputType = graphql.NewNonNull(inputType)
	}
	return inputType
}

func (builder *schemaBuilder) resolveNamedInputType(name string) graphql.Input {
	switch name {
	case "String":
		return graphql.String
	case "Int":
		return graphql.Int
	case "Float":
		return graphql.Float
	case "Boolean":
		return graphql.Boolean
	case "ID":
		return graphql.ID
	}

	if enumType, ok := builder.enumTypes[name]; ok {
		return enumType
	}
	if inputType, ok := builder.inputTypes[name]; ok {
		return inputType
	}
	if scalarType, ok := builder.scalarTypes[name]; ok {
		return scalarType
	}

	definition := builder.astSchema.Types[name]
	if definition == nil {
		return builder.getOrBuildScalar(name)
	}

	switch definition.Kind {
	case ast.Enum:
		return builder.getOrBuildEnum(name)
	case ast.InputObject:
		return builder.getOrBuildInputObject(name)
	default:
		return builder.getOrBuildScalar(name)
	}
}

// --- Arguments ---

func (builder *schemaBuilder) buildArguments(argumentDefinitions ast.ArgumentDefinitionList) graphql.FieldConfigArgument {
	if len(argumentDefinitions) == 0 {
		return nil
	}

	arguments := graphql.FieldConfigArgument{}
	for _, argumentDefinition := range argumentDefinitions {
		argumentConfig := &graphql.ArgumentConfig{
			Type:        builder.convertInputType(argumentDefinition.Type),
			Description: argumentDefinition.Description,
		}
		if argumentDefinition.DefaultValue != nil {
			argumentConfig.DefaultValue = argumentDefinition.DefaultValue.Raw
		}
		arguments[argumentDefinition.Name] = argumentConfig
	}
	return arguments
}

// --- Resolver ---

func (builder *schemaBuilder) resolveFieldValue(fieldDefinition *ast.FieldDefinition, queryDirectives []*goast.Directive) interface{} {
	fieldType := fieldDefinition.Type

	if fieldType.Elem != nil {
		listSize := queryDirectiveListSize(queryDirectives, builder.listSize)
		items := make([]interface{}, listSize)
		for i := range items {
			items[i] = builder.resolveElementValue(fieldDefinition, queryDirectives, fieldType.Elem)
		}
		return items
	}

	return builder.resolveElementValue(fieldDefinition, queryDirectives, fieldType)
}

func (builder *schemaBuilder) resolveElementValue(fieldDefinition *ast.FieldDefinition, queryDirectives []*goast.Directive, fieldType *ast.Type) interface{} {
	if fieldType.Elem != nil {
		items := make([]interface{}, builder.listSize)
		for i := range items {
			items[i] = builder.resolveElementValue(fieldDefinition, queryDirectives, fieldType.Elem)
		}
		return items
	}

	typeName := fieldType.NamedType
	definition := builder.astSchema.Types[typeName]

	if definition == nil || definition.Kind == ast.Scalar {
		return builder.resolveScalarValue(fieldDefinition.Name, typeName, queryDirectives)
	}

	return builder.resolveCompositeValue(definition)
}

func (builder *schemaBuilder) resolveScalarValue(fieldName string, typeName string, queryDirectives []*goast.Directive) interface{} {
	if value, ok := queryDirectiveFakeValue(queryDirectives); ok {
		return value
	}
	return fakeScalarValue(fieldName, typeName)
}

func (builder *schemaBuilder) resolveCompositeValue(definition *ast.Definition) interface{} {
	switch definition.Kind {
	case ast.Enum:
		if len(definition.EnumValues) > 0 {
			index := gofakeit.Number(0, len(definition.EnumValues)-1)
			return definition.EnumValues[index].Name
		}
		return nil

	case ast.Object:
		return map[string]interface{}{}

	case ast.Union:
		if len(definition.Types) > 0 {
			index := gofakeit.Number(0, len(definition.Types)-1)
			return map[string]interface{}{"__typename": definition.Types[index]}
		}
		return map[string]interface{}{}

	case ast.Interface:
		possibleTypes := builder.astSchema.PossibleTypes[definition.Name]
		if len(possibleTypes) > 0 {
			index := gofakeit.Number(0, len(possibleTypes)-1)
			return map[string]interface{}{"__typename": possibleTypes[index].Name}
		}
		return map[string]interface{}{}

	default:
		return fakeScalarValue(definition.Name, definition.Name)
	}
}
