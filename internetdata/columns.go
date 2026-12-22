package internetdata

import (
	"context"
	"encoding/json"
	"strconv"

	sdk "github.com/internetdata/sdk-go/v3"
	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

// A column is null where the answer has no value for it: the key's plan leaves the field out, or nothing is known.
// A false flag stays false, since "checked, and no" is an answer.

func text(name string, field string, description string) *plugin.Column {
	return &plugin.Column{
		Name:        name,
		Type:        proto.ColumnType_STRING,
		Description: description,
		Transform:   transform.FromField(field).NullIfZero(),
	}
}

func flag(name string, field string, description string) *plugin.Column {
	return &plugin.Column{
		Name:        name,
		Type:        proto.ColumnType_BOOL,
		Description: description,
		Transform:   transform.FromField(field),
	}
}

func integer(name string, field string, description string) *plugin.Column {
	return &plugin.Column{
		Name:        name,
		Type:        proto.ColumnType_INT,
		Description: description,
		Transform:   transform.FromField(field),
	}
}

// coordinate is a part of an address's location. The API answers 0, 0 within 0 km where it knows none, which is a
// point in the sea, so all three are null then.
func coordinate(name string, field string, description string) *plugin.Column {
	return &plugin.Column{
		Name:        name,
		Type:        proto.ColumnType_DOUBLE,
		Description: description,
		Transform:   transform.FromField(field).Transform(nullIfNowhere).Transform(shortestDecimal),
	}
}

func nullIfNowhere(_ context.Context, d *transform.TransformData) (any, error) {
	if answer, ok := d.HydrateItem.(*sdk.Result); ok {
		at := answer.Location
		if zero(at.Latitude) && zero(at.Longitude) && zero(at.AccuracyRadius) {
			return nil, nil
		}
	}
	return d.Value, nil
}

func zero[T comparable](v *T) bool {
	var none T
	return v == nil || *v == none
}

func object(name string, field string, description string) *plugin.Column {
	return &plugin.Column{
		Name:        name,
		Type:        proto.ColumnType_JSON,
		Description: description,
		Transform:   transform.FromField(field).Transform(nullIfEmptyObject),
	}
}

// shortestDecimal widens a float32 by its shortest decimal, so 37.751 is not read as 37.750999450683594.
func shortestDecimal(_ context.Context, d *transform.TransformData) (any, error) {
	var narrow float32
	switch v := d.Value.(type) {
	case float32:
		narrow = v
	case *float32:
		if v == nil {
			return nil, nil
		}
		narrow = *v
	default:
		return d.Value, nil
	}
	return strconv.ParseFloat(strconv.FormatFloat(float64(narrow), 'g', -1, 32), 64)
}

// nullIfEmptyObject reads an object with nothing in it as null: the API answers {} beside a flag that is false.
func nullIfEmptyObject(_ context.Context, d *transform.TransformData) (any, error) {
	raw, err := json.Marshal(d.Value)
	if err != nil {
		return nil, err
	}
	switch string(raw) {
	case "null", "{}":
		return nil, nil
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	return value, nil
}
