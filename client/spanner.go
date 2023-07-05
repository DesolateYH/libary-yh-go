package client

import (
	"cloud.google.com/go/spanner"
	"context"
	"github.com/AfterShip/gopkg/storage/spannerx"
	"github.com/pkg/errors"
	"google.golang.org/api/option"
)

var (
	FailToNewSpannerClientError = errors.New("failed to init spanner client")
)

func NewSpannerClient(ctx context.Context, database string) (*spannerx.Client, error) {
	// init spanner client
	var spannerOpts []option.ClientOption
	spannerCli, err := spannerx.NewClient(ctx, database, spannerOpts...)
	if err != nil {
		return nil, FailToNewSpannerClientError
	}

	if err = spannerCli.Single().Query(ctx, struct {
		SQL    string
		Params map[string]interface{}
	}{
		SQL: "SELECT 1",
	}).Do(func(r *spanner.Row) error {
		return nil
	}); err != nil {
		return nil, errors.Wrapf(FailToNewSpannerClientError, "databse: %s", database)
	}

	return spannerCli, nil
}
