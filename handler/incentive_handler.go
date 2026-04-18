package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"dift_userinfo_go/user-incentive-history-service/internal/service"
	pb "dift_userinfo_go/user-incentive-history-service/proto/pb/incentive"
)

type IncentiveHandler struct {
	svc service.IncentiveService
}

func NewIncentiveHandler(svc service.IncentiveService) *IncentiveHandler {
	return &IncentiveHandler{svc: svc}
}

// GET /users/:user_id/incentives?limit=20
func (h *IncentiveHandler) GetUserIncentives(c *gin.Context) {
	userID := c.Param("user_id")
	limitStr := c.DefaultQuery("limit", "20")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit"})
		return
	}

	events, err := h.svc.GetUserEvents(context.Background(), userID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var response pb.IncentiveHistoryResponse
	for _, e := range events {
		response.Items = append(response.Items, pb.IncentiveRecord{
			Id:          e.ID,
			Type:        string(e.Type),
			Source:      e.Source,
			Points:      int32(e.Points),
			ReferenceId: e.ReferenceID,
			Metadata:    e.Metadata,
			OccurredAt:  e.OccurredAt.Unix(),
			CreatedAt:   e.CreatedAt.Unix(),
		})
	}

	c.JSON(http.StatusOK, response)
}
