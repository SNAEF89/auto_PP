package clients

import (
	"context"
	"time"

	"auto_PP/conclusion-service/internal/models"
	"auto_PP/conclusion-service/internal/pb/inspectionpb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPCInspectionClient struct {
	client inspectionpb.InspectionServiceClient
}

func NewGRPCInspectionClient(conn *grpc.ClientConn) *GRPCInspectionClient {
	return &GRPCInspectionClient{
		client: inspectionpb.NewInspectionServiceClient(conn),
	}
}

func (c *GRPCInspectionClient) GetInspection(
	ctx context.Context,
	id int64,
) (models.InspectionResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	response, err := c.client.GetInspection(
		ctx,
		&inspectionpb.GetInspectionRequest{
			InspectionId: id,
		},
	)

	if err != nil {
		switch status.Code(err) {
		case codes.NotFound:
			return models.InspectionResult{}, models.ErrInspectionNotFound

		case codes.InvalidArgument:
			return models.InspectionResult{}, models.ErrInvalidInspectionID

		case codes.Unavailable:
			return models.InspectionResult{}, models.ErrInspectionUnavailable

		case codes.DeadlineExceeded:
			return models.InspectionResult{}, models.ErrInspectionTimeout

		default:
			return models.InspectionResult{}, err
		}
	}

	result := models.InspectionResult{
		InspectionID: response.InspectionId,
		Status:       response.Status,
		BrakesOK:     response.BrakesOk,
		SteeringOK:   response.SteeringOk,
		LightsOK:     response.LightsOk,
		TiresOK:      response.TiresOk,
		WipersOK:     response.WipersOk,
	}

	return result, nil
}
