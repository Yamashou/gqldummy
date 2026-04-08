package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/brianvoe/gofakeit/v7"
)

type fakerFunc func() interface{}

var exactFieldFakers = map[string]fakerFunc{
	"id":          func() interface{} { return gofakeit.UUID() },
	"email":       func() interface{} { return gofakeit.Email() },
	"firstname":   func() interface{} { return gofakeit.FirstName() },
	"first_name":  func() interface{} { return gofakeit.FirstName() },
	"lastname":    func() interface{} { return gofakeit.LastName() },
	"last_name":   func() interface{} { return gofakeit.LastName() },
	"name":        func() interface{} { return gofakeit.Name() },
	"fullname":    func() interface{} { return gofakeit.Name() },
	"full_name":   func() interface{} { return gofakeit.Name() },
	"phone":       func() interface{} { return gofakeit.Phone() },
	"url":         func() interface{} { return gofakeit.URL() },
	"link":        func() interface{} { return gofakeit.URL() },
	"href":        func() interface{} { return gofakeit.URL() },
	"city":        func() interface{} { return gofakeit.City() },
	"state":       func() interface{} { return gofakeit.State() },
	"country":     func() interface{} { return gofakeit.Country() },
	"zip":         func() interface{} { return gofakeit.Zip() },
	"zipcode":     func() interface{} { return gofakeit.Zip() },
	"postalcode":  func() interface{} { return gofakeit.Zip() },
	"postal_code": func() interface{} { return gofakeit.Zip() },
	"title":       func() interface{} { return gofakeit.Sentence(3) },
	"description": func() interface{} { return gofakeit.Paragraph(1, 3, 5, " ") },
	"body":        func() interface{} { return gofakeit.Paragraph(1, 3, 5, " ") },
	"content":     func() interface{} { return gofakeit.Paragraph(1, 3, 5, " ") },
	"text":        func() interface{} { return gofakeit.Paragraph(1, 3, 5, " ") },
	"bio":         func() interface{} { return gofakeit.Paragraph(1, 3, 5, " ") },
	"summary":     func() interface{} { return gofakeit.Paragraph(1, 3, 5, " ") },
	"username":    func() interface{} { return gofakeit.Username() },
	"user_name":   func() interface{} { return gofakeit.Username() },
	"avatar": func() interface{} {
		return fmt.Sprintf("https://picsum.photos/seed/%s/640/480", gofakeit.UUID()[:8])
	},
	"image": func() interface{} {
		return fmt.Sprintf("https://picsum.photos/seed/%s/640/480", gofakeit.UUID()[:8])
	},
	"photo": func() interface{} {
		return fmt.Sprintf("https://picsum.photos/seed/%s/640/480", gofakeit.UUID()[:8])
	},
	"picture": func() interface{} {
		return fmt.Sprintf("https://picsum.photos/seed/%s/640/480", gofakeit.UUID()[:8])
	},
	"color":        func() interface{} { return gofakeit.HexColor() },
	"company":      func() interface{} { return gofakeit.Company() },
	"organization": func() interface{} { return gofakeit.Company() },
	"jobtitle":     func() interface{} { return gofakeit.JobTitle() },
	"job_title":    func() interface{} { return gofakeit.JobTitle() },
	"job":          func() interface{} { return gofakeit.JobTitle() },
	"latitude":     func() interface{} { return gofakeit.Latitude() },
	"lat":          func() interface{} { return gofakeit.Latitude() },
	"longitude":    func() interface{} { return gofakeit.Longitude() },
	"lng":          func() interface{} { return gofakeit.Longitude() },
	"lon":          func() interface{} { return gofakeit.Longitude() },
	"ip":           func() interface{} { return gofakeit.IPv4Address() },
	"ipaddress":    func() interface{} { return gofakeit.IPv4Address() },
	"ip_address":   func() interface{} { return gofakeit.IPv4Address() },
	"useragent":    func() interface{} { return gofakeit.UserAgent() },
	"user_agent":   func() interface{} { return gofakeit.UserAgent() },
	"amount":       func() interface{} { return gofakeit.Price(1, 1000) },
	"cost":         func() interface{} { return gofakeit.Price(1, 1000) },
	"currency":     func() interface{} { return gofakeit.CurrencyShort() },
}

type suffixMatcher struct {
	suffix string
	faker  fakerFunc
}

var suffixFieldFakers = []suffixMatcher{
	{"id", func() interface{} { return gofakeit.UUID() }},
	{"email", func() interface{} { return gofakeit.Email() }},
	{"url", func() interface{} { return gofakeit.URL() }},
	{"color", func() interface{} { return gofakeit.HexColor() }},
	{"count", func() interface{} { return gofakeit.Number(0, 100) }},
	{"at", func() interface{} { return gofakeit.Date().Format(time.RFC3339) }},
}

type containsMatcher struct {
	substring string
	faker     fakerFunc
}

var containsFieldFakers = []containsMatcher{
	{"phone", func() interface{} { return gofakeit.Phone() }},
	{"image", func() interface{} {
		return fmt.Sprintf("https://picsum.photos/seed/%s/640/480", gofakeit.UUID()[:8])
	}},
	{"avatar", func() interface{} {
		return fmt.Sprintf("https://picsum.photos/seed/%s/640/480", gofakeit.UUID()[:8])
	}},
	{"price", func() interface{} { return gofakeit.Price(1, 1000) }},
	{"date", func() interface{} { return gofakeit.Date().Format(time.RFC3339) }},
	{"time", func() interface{} { return gofakeit.Date().Format(time.RFC3339) }},
}

func fakeScalarValue(fieldName string, typeName string) interface{} {
	if value, ok := fakeByFieldName(fieldName, typeName); ok {
		return value
	}
	return fakeByTypeName(typeName)
}

func fakeByFieldName(fieldName string, typeName string) (interface{}, bool) {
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

func fakeByTypeName(typeName string) interface{} {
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
		return map[string]interface{}{"key": gofakeit.Word(), "value": gofakeit.Word()}
	default:
		return gofakeit.Word()
	}
}
