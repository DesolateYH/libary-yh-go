package client

import (
	"cloud.google.com/go/bigquery"
	"context"
)

const defaultProjectID = "aftership"

func NewBigQueryClient(ctx context.Context, projectID *string) (*bigquery.Client, error) {
	var finalProjectID string
	if projectID == nil {
		finalProjectID = defaultProjectID
	} else {
		finalProjectID = *projectID
	}

	return bigquery.NewClient(ctx, finalProjectID)
}
