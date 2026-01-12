package billing

import (
	"net/http"
	"prazzo-api/internal/shared/utils"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// ============================================
// BILLING OVERVIEW & STATS
// ============================================

// GetBillingOverview godoc
// @Summary Visao geral de billing (SuperAdmin)
// @Description Retorna visao geral de faturamento do sistema
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=BillingOverviewResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/overview [get]
func (h *Handler) GetBillingOverview(c *gin.Context) {
	overview, err := h.service.GetBillingOverview(c.Request.Context())
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Billing overview retrieved successfully", overview)
}

// GetBillingStats godoc
// @Summary Estatisticas de billing (SuperAdmin)
// @Description Retorna estatisticas detalhadas de billing
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=BillingStatsResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/stats [get]
func (h *Handler) GetBillingStats(c *gin.Context) {
	stats, err := h.service.GetBillingStats(c.Request.Context())
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Billing stats retrieved successfully", stats)
}

// ============================================
// PLANS
// ============================================

// GetPlans godoc
// @Summary Listar planos de billing
// @Description Lista todos os planos de billing disponiveis
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string false "Filter by status"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/plans [get]
func (h *Handler) GetPlans(c *gin.Context) {
	var query PlanListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	plans, total, err := h.service.GetPlans(c.Request.Context(), query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, plans, query.Page, query.Limit, total)
}

// CreatePlan godoc
// @Summary Criar novo plano de billing
// @Description Cria um novo plano de billing
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body CreatePlanRequest true "Plan data"
// @Success 201 {object} utils.SuccessResponse{data=PlanResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/plans [post]
func (h *Handler) CreatePlan(c *gin.Context) {
	var req CreatePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	plan, err := h.service.CreatePlan(c.Request.Context(), req)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusCreated, "Plan created successfully", plan)
}

// GetPlanByID godoc
// @Summary Obter plano por ID
// @Description Retorna detalhes de um plano especifico
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Plan ID"
// @Success 200 {object} utils.SuccessResponse{data=PlanResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/plans/{id} [get]
func (h *Handler) GetPlanByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid plan ID", nil)
		return
	}

	plan, err := h.service.GetPlanByID(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "plan not found" {
			utils.SendNotFound(c, "Plan")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Plan retrieved successfully", plan)
}

// UpdatePlan godoc
// @Summary Atualizar plano
// @Description Atualiza um plano existente
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Plan ID"
// @Param body body UpdatePlanRequest true "Plan data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/plans/{id} [put]
func (h *Handler) UpdatePlan(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid plan ID", nil)
		return
	}

	var req UpdatePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.UpdatePlan(c.Request.Context(), id, req); err != nil {
		if err.Error() == "plan not found" {
			utils.SendNotFound(c, "Plan")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Plan updated successfully", nil)
}

// DeletePlan godoc
// @Summary Deletar plano
// @Description Remove um plano (soft delete)
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Plan ID"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/plans/{id} [delete]
func (h *Handler) DeletePlan(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid plan ID", nil)
		return
	}

	if err := h.service.DeletePlan(c.Request.Context(), id); err != nil {
		if err.Error() == "plan not found" {
			utils.SendNotFound(c, "Plan")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Plan deleted successfully", nil)
}

// ============================================
// SUBSCRIPTIONS
// ============================================

// GetSubscriptions godoc
// @Summary Listar subscriptions
// @Description Lista todas as subscriptions
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param company_id query string false "Filter by company ID"
// @Param plan_id query string false "Filter by plan ID"
// @Param status query string false "Filter by status"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/subscriptions [get]
func (h *Handler) GetSubscriptions(c *gin.Context) {
	var query SubscriptionListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	subs, total, err := h.service.GetSubscriptions(c.Request.Context(), query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, subs, query.Page, query.Limit, total)
}

// CreateSubscription godoc
// @Summary Criar subscription
// @Description Cria uma nova subscription para uma empresa
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body CreateSubscriptionRequest true "Subscription data"
// @Success 201 {object} utils.SuccessResponse{data=SubscriptionResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/subscriptions [post]
func (h *Handler) CreateSubscription(c *gin.Context) {
	var req CreateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	sub, err := h.service.CreateSubscription(c.Request.Context(), req)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SendSuccess(c, http.StatusCreated, "Subscription created successfully", sub)
}

// GetSubscriptionByID godoc
// @Summary Obter subscription por ID
// @Description Retorna detalhes de uma subscription especifica
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Subscription ID"
// @Success 200 {object} utils.SuccessResponse{data=SubscriptionResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/subscriptions/{id} [get]
func (h *Handler) GetSubscriptionByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid subscription ID", nil)
		return
	}

	sub, err := h.service.GetSubscriptionByID(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "subscription not found" {
			utils.SendNotFound(c, "Subscription")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Subscription retrieved successfully", sub)
}

// UpdateSubscription godoc
// @Summary Atualizar subscription
// @Description Atualiza uma subscription existente
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Subscription ID"
// @Param body body UpdateSubscriptionRequest true "Subscription data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/subscriptions/{id} [put]
func (h *Handler) UpdateSubscription(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid subscription ID", nil)
		return
	}

	var req UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.UpdateSubscription(c.Request.Context(), id, req); err != nil {
		if err.Error() == "subscription not found" {
			utils.SendNotFound(c, "Subscription")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Subscription updated successfully", nil)
}

// CancelSubscription godoc
// @Summary Cancelar subscription
// @Description Cancela uma subscription
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Subscription ID"
// @Param body body CancelSubscriptionRequest true "Cancel data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/subscriptions/{id}/cancel [post]
func (h *Handler) CancelSubscription(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid subscription ID", nil)
		return
	}

	var req CancelSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Allow empty body for simple cancellation
		req = CancelSubscriptionRequest{}
	}

	if err := h.service.CancelSubscription(c.Request.Context(), id, req); err != nil {
		if err.Error() == "subscription not found" {
			utils.SendNotFound(c, "Subscription")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Subscription canceled successfully", nil)
}

// UpgradeSubscription godoc
// @Summary Upgrade/Downgrade subscription
// @Description Altera o plano de uma subscription
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Subscription ID"
// @Param body body UpgradeSubscriptionRequest true "Upgrade data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/subscriptions/{id}/upgrade [post]
func (h *Handler) UpgradeSubscription(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid subscription ID", nil)
		return
	}

	var req UpgradeSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.UpgradeSubscription(c.Request.Context(), id, req); err != nil {
		if err.Error() == "subscription not found" || err.Error() == "plan not found" {
			utils.SendNotFound(c, err.Error())
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Subscription upgraded successfully", nil)
}

// ============================================
// INVOICES
// ============================================

// GetInvoices godoc
// @Summary Listar invoices
// @Description Lista todas as invoices
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param company_id query string false "Filter by company ID"
// @Param subscription_id query string false "Filter by subscription ID"
// @Param status query string false "Filter by status"
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/invoices [get]
func (h *Handler) GetInvoices(c *gin.Context) {
	var query InvoiceListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	invoices, total, err := h.service.GetInvoices(c.Request.Context(), query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, invoices, query.Page, query.Limit, total)
}

// GenerateInvoice godoc
// @Summary Gerar invoice
// @Description Gera uma nova invoice para uma empresa
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body GenerateInvoiceRequest true "Invoice data"
// @Success 201 {object} utils.SuccessResponse{data=InvoiceResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/invoices [post]
func (h *Handler) GenerateInvoice(c *gin.Context) {
	var req GenerateInvoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	invoice, err := h.service.GenerateInvoice(c.Request.Context(), req)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SendSuccess(c, http.StatusCreated, "Invoice generated successfully", invoice)
}

// GetInvoiceByID godoc
// @Summary Obter invoice por ID
// @Description Retorna detalhes de uma invoice especifica
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Invoice ID"
// @Success 200 {object} utils.SuccessResponse{data=InvoiceResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/invoices/{id} [get]
func (h *Handler) GetInvoiceByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid invoice ID", nil)
		return
	}

	invoice, err := h.service.GetInvoiceByID(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "invoice not found" {
			utils.SendNotFound(c, "Invoice")
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Invoice retrieved successfully", invoice)
}

// MarkInvoicePaid godoc
// @Summary Marcar invoice como paga
// @Description Marca uma invoice como paga manualmente
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Invoice ID"
// @Param body body MarkInvoicePaidRequest true "Payment data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/invoices/{id}/mark-paid [post]
func (h *Handler) MarkInvoicePaid(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid invoice ID", nil)
		return
	}

	var req MarkInvoicePaidRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	if err := h.service.MarkInvoicePaid(c.Request.Context(), id, req); err != nil {
		if err.Error() == "invoice not found" {
			utils.SendNotFound(c, "Invoice")
			return
		}
		if err.Error() == "invoice is already paid" {
			utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Invoice marked as paid successfully", nil)
}

// ============================================
// PAYMENTS
// ============================================

// GetPayments godoc
// @Summary Listar payments
// @Description Lista todos os payments
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param company_id query string false "Filter by company ID"
// @Param invoice_id query string false "Filter by invoice ID"
// @Param status query string false "Filter by status"
// @Param method query string false "Filter by method"
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.PaginationResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/payments [get]
func (h *Handler) GetPayments(c *gin.Context) {
	var query PaymentListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.Limit = 20
	}

	payments, total, err := h.service.GetPayments(c.Request.Context(), query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendPaginated(c, payments, query.Page, query.Limit, total)
}

// ProcessPayment godoc
// @Summary Processar payment
// @Description Processa um pagamento para uma invoice
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body ProcessPaymentRequest true "Payment data"
// @Success 201 {object} utils.SuccessResponse{data=PaymentResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/payments [post]
func (h *Handler) ProcessPayment(c *gin.Context) {
	var req ProcessPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendValidationError(c, err.Error())
		return
	}

	payment, err := h.service.ProcessPayment(c.Request.Context(), req)
	if err != nil {
		if err.Error() == "invoice not found" {
			utils.SendNotFound(c, "Invoice")
			return
		}
		if err.Error() == "invoice is already paid" {
			utils.SendError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusCreated, "Payment processed successfully", payment)
}

// ============================================
// REVENUE REPORT
// ============================================

// GetRevenueReport godoc
// @Summary Relatorio de receita
// @Description Gera relatorio detalhado de receita
// @Tags SuperAdmin Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Param group_by query string false "Group by (day, week, month)"
// @Param include_tax query bool false "Include tax calculations"
// @Success 200 {object} utils.SuccessResponse{data=RevenueReportResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/superadmin/billing/revenue-report [get]
func (h *Handler) GetRevenueReport(c *gin.Context) {
	var query RevenueReportQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.GroupBy = "month"
	}

	report, err := h.service.GetRevenueReport(c.Request.Context(), query)
	if err != nil {
		utils.SendInternalError(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Revenue report generated successfully", report)
}
