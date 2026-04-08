package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/graphql-go/graphql"
	goast "github.com/graphql-go/graphql/language/ast"
)

var dummyFakers = map[string]fakerFunc{
	"name":       func() interface{} { return gofakeit.Name() },
	"first_name": func() interface{} { return gofakeit.FirstName() },
	"last_name":  func() interface{} { return gofakeit.LastName() },
	"email":      func() interface{} { return gofakeit.Email() },
	"phone":      func() interface{} { return gofakeit.Phone() },
	"username":   func() interface{} { return gofakeit.Username() },
	"url":        func() interface{} { return gofakeit.URL() },
	"uuid":       func() interface{} { return gofakeit.UUID() },
	"city":       func() interface{} { return gofakeit.City() },
	"state":      func() interface{} { return gofakeit.State() },
	"country":    func() interface{} { return gofakeit.Country() },
	"zip":        func() interface{} { return gofakeit.Zip() },
	"latitude":   func() interface{} { return gofakeit.Latitude() },
	"longitude":  func() interface{} { return gofakeit.Longitude() },
	"company":    func() interface{} { return gofakeit.Company() },
	"job_title":  func() interface{} { return gofakeit.JobTitle() },
	"sentence":   func() interface{} { return gofakeit.Sentence(5) },
	"paragraph":  func() interface{} { return gofakeit.Paragraph(1, 3, 5, " ") },
	"date":       func() interface{} { return gofakeit.Date().Format(time.RFC3339) },
	"image": func() interface{} {
		return fmt.Sprintf("https://picsum.photos/seed/%s/640/480", gofakeit.UUID()[:8])
	},
	"color":      func() interface{} { return gofakeit.HexColor() },
	"ip":         func() interface{} { return gofakeit.IPv4Address() },
	"price":      func() interface{} { return gofakeit.Price(1, 1000) },
	"currency":   func() interface{} { return gofakeit.CurrencyShort() },
	"user_agent": func() interface{} { return gofakeit.UserAgent() },
	"bool":       func() interface{} { return gofakeit.Bool() },
}

type directiveHelpEntry struct {
	directive   string
	description string
	example     string
}

var directiveHelpEntries = []directiveHelpEntry{
	{
		directive:   "@dummy(type: String!)",
		description: "Specify dummy data type by name (see types below)",
		example:     `name @dummy(type: "email")`,
	},
	{
		directive:   "@dummy_list_size(size: Int!)",
		description: "Override the number of items in a list field",
		example:     "posts @dummy_list_size(size: 5) { ... }",
	},
	{
		directive:   "@dummy_int(min: Int, max: Int)",
		description: "Random integer in range (default: 0-10000)",
		example:     "age @dummy_int(min: 18, max: 65)",
	},
	{
		directive:   "@dummy_float(min: Float, max: Float)",
		description: "Random float in range (default: 0-10000)",
		example:     "score @dummy_float(min: 0, max: 100)",
	},
	{
		directive:   "@dummy_custom(value: String!)",
		description: "Always return the specified fixed value",
		example:     `name @dummy_custom(value: "hello world")`,
	},
	{directive: "@dummy_name", description: "Full name", example: `"Taro Yamada"`},
	{directive: "@dummy_first_name", description: "First name", example: `"Taro"`},
	{directive: "@dummy_last_name", description: "Last name", example: `"Yamada"`},
	{directive: "@dummy_email", description: "Email address", example: `"taro@example.com"`},
	{directive: "@dummy_phone", description: "Phone number", example: `"090-1234-5678"`},
	{directive: "@dummy_username", description: "Username", example: `"cool_taro42"`},
	{directive: "@dummy_url", description: "URL", example: `"https://example.com/path"`},
	{directive: "@dummy_uuid", description: "UUID v4", example: `"550e8400-e29b-41d4-a716-446655440000"`},
	{directive: "@dummy_city", description: "City name", example: `"San Francisco"`},
	{directive: "@dummy_state", description: "State name", example: `"California"`},
	{directive: "@dummy_country", description: "Country name", example: `"Japan"`},
	{directive: "@dummy_zip", description: "Zip / postal code", example: `"94102"`},
	{directive: "@dummy_latitude", description: "Latitude (-90 to 90)", example: `35.6762`},
	{directive: "@dummy_longitude", description: "Longitude (-180 to 180)", example: `139.6503`},
	{directive: "@dummy_company", description: "Company name", example: `"Acme Inc."`},
	{directive: "@dummy_job_title", description: "Job title", example: `"Software Engineer"`},
	{directive: "@dummy_sentence", description: "Random sentence", example: `"The quick brown fox jumps."`},
	{directive: "@dummy_paragraph", description: "Random paragraph", example: "(multiple sentences)"},
	{directive: "@dummy_date", description: "Date in RFC3339 format", example: `"2024-01-15T09:30:00Z"`},
	{directive: "@dummy_image", description: "Image URL (picsum.photos)", example: `"https://picsum.photos/seed/abc/640/480"`},
	{directive: "@dummy_color", description: "Hex color code", example: `"#ff6600"`},
	{directive: "@dummy_ip", description: "IPv4 address", example: `"192.168.1.100"`},
	{directive: "@dummy_price", description: "Price (1-1000)", example: `49.99`},
	{directive: "@dummy_currency", description: "Currency code", example: `"USD"`},
	{directive: "@dummy_user_agent", description: "User-Agent string", example: `"Mozilla/5.0 ..."`},
	{directive: "@dummy_bool", description: "Random boolean", example: `true`},
}

func printDirectivesHelp() {
	fmt.Println("gqldummy - Available Query Directives")
	fmt.Println("======================================")
	fmt.Println()
	fmt.Println("Add these directives to fields in your GraphQL query to control dummy data generation.")
	fmt.Println("Without directives, gqldummy auto-detects appropriate data from field names and types.")
	fmt.Println()

	for _, entry := range directiveHelpEntries {
		fmt.Printf("  %-40s %s\n", entry.directive, entry.description)
		fmt.Printf("  %-40s example: %v\n", "", entry.example)
		fmt.Println()
	}

	fmt.Println("Usage Example:")
	fmt.Println()
	fmt.Println("  query {")
	fmt.Println("    users @dummy_list_size(size: 5) {")
	fmt.Println("      id")
	fmt.Println("      name @dummy_name")
	fmt.Println("      email @dummy_email")
	fmt.Println("      age @dummy_int(min: 18, max: 65)")
	fmt.Println(`      role @dummy(type: "job_title")`)
	fmt.Println("      posts @dummy_list_size(size: 2) {")
	fmt.Println("        title @dummy_sentence")
	fmt.Println("      }")
	fmt.Println("    }")
	fmt.Println("  }")
	fmt.Println()
	fmt.Println("Available types for @dummy(type: \"...\"):")
	fmt.Print("  ")
	typeNames := make([]string, 0, len(dummyFakers))
	for typeName := range dummyFakers {
		typeNames = append(typeNames, typeName)
	}
	sort.Strings(typeNames)
	fmt.Println(strings.Join(typeNames, ", "))
}

func buildDummyDirectives() []*graphql.Directive {
	directives := make([]*graphql.Directive, 0, len(dummyFakers)+4)

	directives = append(directives, graphql.NewDirective(graphql.DirectiveConfig{
		Name:        "dummy",
		Description: "Specify dummy data type by name",
		Locations:   []string{"FIELD"},
		Args: graphql.FieldConfigArgument{
			"type": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
		},
	}))

	directives = append(directives, graphql.NewDirective(graphql.DirectiveConfig{
		Name:        "dummy_list_size",
		Description: "Override list size for this field",
		Locations:   []string{"FIELD"},
		Args: graphql.FieldConfigArgument{
			"size": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)},
		},
	}))

	directives = append(directives, graphql.NewDirective(graphql.DirectiveConfig{
		Name:        "dummy_int",
		Description: "Generate random integer in range",
		Locations:   []string{"FIELD"},
		Args: graphql.FieldConfigArgument{
			"min": &graphql.ArgumentConfig{Type: graphql.Int, DefaultValue: 0},
			"max": &graphql.ArgumentConfig{Type: graphql.Int, DefaultValue: 10000},
		},
	}))

	directives = append(directives, graphql.NewDirective(graphql.DirectiveConfig{
		Name:        "dummy_float",
		Description: "Generate random float in range",
		Locations:   []string{"FIELD"},
		Args: graphql.FieldConfigArgument{
			"min": &graphql.ArgumentConfig{Type: graphql.Float, DefaultValue: 0.0},
			"max": &graphql.ArgumentConfig{Type: graphql.Float, DefaultValue: 10000.0},
		},
	}))

	directives = append(directives, graphql.NewDirective(graphql.DirectiveConfig{
		Name:        "dummy_custom",
		Description: "Return a fixed custom value",
		Locations:   []string{"FIELD"},
		Args: graphql.FieldConfigArgument{
			"value": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
		},
	}))

	for fakerName := range dummyFakers {
		directives = append(directives, graphql.NewDirective(graphql.DirectiveConfig{
			Name:      "dummy_" + fakerName,
			Locations: []string{"FIELD"},
		}))
	}

	return directives
}

func queryDirectiveFakeValue(directives []*goast.Directive) (interface{}, bool) {
	for _, directive := range directives {
		directiveName := directive.Name.Value
		if !strings.HasPrefix(directiveName, "dummy") {
			continue
		}

		if directiveName == "dummy" {
			return resolveGenericDummyQuery(directive)
		}

		if directiveName == "dummy_list_size" {
			continue
		}

		if directiveName == "dummy_custom" {
			return resolveCustomDirective(directive)
		}

		if directiveName == "dummy_int" {
			minValue := getQueryIntArgument(directive, "min", 0)
			maxValue := getQueryIntArgument(directive, "max", 10000)
			return gofakeit.Number(minValue, maxValue), true
		}

		if directiveName == "dummy_float" {
			minValue := getQueryFloatArgument(directive, "min", 0)
			maxValue := getQueryFloatArgument(directive, "max", 10000)
			return gofakeit.Price(minValue, maxValue), true
		}

		fakerKey := strings.TrimPrefix(directiveName, "dummy_")
		if faker, ok := dummyFakers[fakerKey]; ok {
			return faker(), true
		}
	}
	return nil, false
}

func resolveCustomDirective(directive *goast.Directive) (interface{}, bool) {
	valueArgument := findQueryArgument(directive.Arguments, "value")
	if valueArgument == nil || valueArgument.Value == nil {
		return nil, false
	}
	customValue, ok := valueArgument.Value.GetValue().(string)
	if !ok {
		return nil, false
	}
	return customValue, true
}

func resolveGenericDummyQuery(directive *goast.Directive) (interface{}, bool) {
	typeArgument := findQueryArgument(directive.Arguments, "type")
	if typeArgument == nil || typeArgument.Value == nil {
		return nil, false
	}
	typeValue, ok := typeArgument.Value.GetValue().(string)
	if !ok {
		return nil, false
	}
	if faker, ok := dummyFakers[typeValue]; ok {
		return faker(), true
	}
	return nil, false
}

func queryDirectiveListSize(directives []*goast.Directive, defaultSize int) int {
	for _, directive := range directives {
		if directive.Name.Value == "dummy_list_size" {
			return getQueryIntArgument(directive, "size", defaultSize)
		}
	}
	return defaultSize
}

func findQueryArgument(arguments []*goast.Argument, argumentName string) *goast.Argument {
	for _, argument := range arguments {
		if argument.Name != nil && argument.Name.Value == argumentName {
			return argument
		}
	}
	return nil
}

func getQueryIntArgument(directive *goast.Directive, argumentName string, defaultValue int) int {
	argument := findQueryArgument(directive.Arguments, argumentName)
	if argument == nil || argument.Value == nil {
		return defaultValue
	}
	raw, ok := argument.Value.GetValue().(string)
	if !ok {
		return defaultValue
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return defaultValue
	}
	return value
}

func getQueryFloatArgument(directive *goast.Directive, argumentName string, defaultValue float64) float64 {
	argument := findQueryArgument(directive.Arguments, argumentName)
	if argument == nil || argument.Value == nil {
		return defaultValue
	}
	raw, ok := argument.Value.GetValue().(string)
	if !ok {
		return defaultValue
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return defaultValue
	}
	return value
}
