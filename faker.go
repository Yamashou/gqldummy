package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/brianvoe/gofakeit/v7"
)

type fakerFunc func() any

var exactFieldFakers = map[string]fakerFunc{
	"id":          func() any { return gofakeit.UUID() },
	"email":       func() any { return gofakeit.Email() },
	"firstname":   func() any { return gofakeit.FirstName() },
	"first_name":  func() any { return gofakeit.FirstName() },
	"lastname":    func() any { return gofakeit.LastName() },
	"last_name":   func() any { return gofakeit.LastName() },
	"name":        func() any { return gofakeit.Name() },
	"fullname":    func() any { return gofakeit.Name() },
	"full_name":   func() any { return gofakeit.Name() },
	"phone":       func() any { return gofakeit.Phone() },
	"url":         func() any { return gofakeit.URL() },
	"link":        func() any { return gofakeit.URL() },
	"href":        func() any { return gofakeit.URL() },
	"city":        func() any { return gofakeit.City() },
	"state":       func() any { return gofakeit.State() },
	"country":     func() any { return gofakeit.Country() },
	"zip":         func() any { return gofakeit.Zip() },
	"zipcode":     func() any { return gofakeit.Zip() },
	"postalcode":  func() any { return gofakeit.Zip() },
	"postal_code": func() any { return gofakeit.Zip() },
	"title":       func() any { return gofakeit.Sentence(3) },
	"description": func() any { return gofakeit.Paragraph(1, 3, 5, " ") },
	"body":        func() any { return gofakeit.Paragraph(1, 3, 5, " ") },
	"content":     func() any { return gofakeit.Paragraph(1, 3, 5, " ") },
	"text":        func() any { return gofakeit.Paragraph(1, 3, 5, " ") },
	"bio":         func() any { return gofakeit.Paragraph(1, 3, 5, " ") },
	"summary":     func() any { return gofakeit.Paragraph(1, 3, 5, " ") },
	"username":    func() any { return gofakeit.Username() },
	"user_name":   func() any { return gofakeit.Username() },
	"avatar": func() any {
		return fmt.Sprintf("https://picsum.photos/seed/%s/640/480", gofakeit.UUID()[:8])
	},
	"image": func() any {
		return fmt.Sprintf("https://picsum.photos/seed/%s/640/480", gofakeit.UUID()[:8])
	},
	"photo": func() any {
		return fmt.Sprintf("https://picsum.photos/seed/%s/640/480", gofakeit.UUID()[:8])
	},
	"picture": func() any {
		return fmt.Sprintf("https://picsum.photos/seed/%s/640/480", gofakeit.UUID()[:8])
	},
	"color":        func() any { return gofakeit.HexColor() },
	"company":      func() any { return gofakeit.Company() },
	"organization": func() any { return gofakeit.Company() },
	"jobtitle":     func() any { return gofakeit.JobTitle() },
	"job_title":    func() any { return gofakeit.JobTitle() },
	"job":          func() any { return gofakeit.JobTitle() },
	"latitude":     func() any { return gofakeit.Latitude() },
	"lat":          func() any { return gofakeit.Latitude() },
	"longitude":    func() any { return gofakeit.Longitude() },
	"lng":          func() any { return gofakeit.Longitude() },
	"lon":          func() any { return gofakeit.Longitude() },
	"ip":           func() any { return gofakeit.IPv4Address() },
	"ipaddress":    func() any { return gofakeit.IPv4Address() },
	"ip_address":   func() any { return gofakeit.IPv4Address() },
	"useragent":    func() any { return gofakeit.UserAgent() },
	"user_agent":   func() any { return gofakeit.UserAgent() },
	"amount":       func() any { return gofakeit.Price(1, 1000) },
	"cost":         func() any { return gofakeit.Price(1, 1000) },
	"currency":     func() any { return gofakeit.CurrencyShort() },
}

type suffixMatcher struct {
	suffix string
	faker  fakerFunc
}

var suffixFieldFakers = []suffixMatcher{
	{"id", func() any { return gofakeit.UUID() }},
	{"email", func() any { return gofakeit.Email() }},
	{"url", func() any { return gofakeit.URL() }},
	{"color", func() any { return gofakeit.HexColor() }},
	{"count", func() any { return gofakeit.Number(0, 100) }},
	{"at", func() any { return gofakeit.Date().Format(time.RFC3339) }},
}

type containsMatcher struct {
	substring string
	faker     fakerFunc
}

var containsFieldFakers = []containsMatcher{
	{"phone", func() any { return gofakeit.Phone() }},
	{"image", func() any {
		return fmt.Sprintf("https://picsum.photos/seed/%s/640/480", gofakeit.UUID()[:8])
	}},
	{"avatar", func() any {
		return fmt.Sprintf("https://picsum.photos/seed/%s/640/480", gofakeit.UUID()[:8])
	}},
	{"price", func() any { return gofakeit.Price(1, 1000) }},
	{"date", func() any { return gofakeit.Date().Format(time.RFC3339) }},
	{"time", func() any { return gofakeit.Date().Format(time.RFC3339) }},
}

func fakeScalarValue(fieldName string, typeName string) any {
	if value, ok := fakeByFieldName(fieldName, typeName); ok {
		return value
	}
	return fakeByTypeName(typeName)
}

func fakeByFieldName(fieldName string, typeName string) (any, bool) {
	lower := strings.ToLower(fieldName)

	if faker, ok := exactFieldFakers[lower]; ok {
		return faker(), true
	}

	if lower == "age" && typeName == "Int" {
		return gofakeit.Number(18, 80), true
	}
	if lower == "total" && typeName == "Int" {
		return gofakeit.Number(0, 100), true
	}

	for _, suffixMatcher := range suffixFieldFakers {
		if strings.HasSuffix(lower, suffixMatcher.suffix) {
			return suffixMatcher.faker(), true
		}
	}

	for _, containsMatcher := range containsFieldFakers {
		if strings.Contains(lower, containsMatcher.substring) {
			return containsMatcher.faker(), true
		}
	}

	return nil, false
}

func fakeByTypeName(typeName string) any {
	switch typeName {
	case "String":
		return gofakeit.Sentence(5)
	case "Int":
		return gofakeit.Number(1, 10000)
	case "Float":
		return gofakeit.Price(0, 10000)
	case "Boolean":
		return gofakeit.Bool()
	case "ID":
		return gofakeit.UUID()
	case "DateTime", "Date":
		return gofakeit.Date().Format(time.RFC3339)
	case "Time":
		return gofakeit.Date().Format("15:04:05")
	case "JSON", "JSONObject", "Map":
		return map[string]any{"key": gofakeit.Word(), "value": gofakeit.Word()}
	default:
		return gofakeit.Word()
	}
}
