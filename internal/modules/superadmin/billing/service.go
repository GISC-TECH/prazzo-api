package billing

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// ============================================
// BILLING OVERVIEW & STATS
// ============================================

// GetBillingOverview retrieves global billing overview
func (s *Service) GetBillingOverview(ctx context.Context) (*BillingOverviewResponse, error) {
	mrr, err := s.repo.CalculateMRR(ctx)
	if err != nil {
		return nil, err
	}

	activeSubscriptions, err := s.repo.CountActiveSubscriptions(ctx)
	if err != nil {
		return nil, err
	}

	pendingInvoices, err := s.repo.CountPendingInvoices(ctx)
	if err != nil {
		return nil, err
	}

	overdueInvoices, err := s.repo.CountOverdueInvoices(ctx)
	if err != nil {
		return nil, err
	}

	revenueByPlan, err := s.repo.GetRevenueByPlan(ctx)
	if err != nil {
		return nil, err
	}

	revenueByMonth, err := s.repo.GetRevenueByMonth(ctx)
	if err != nil {
		return nil, err
	}

	topPayingCompanies, err := s.repo.GetTopPayingCompanies(ctx)
	if err != nil {
		return nil, err
	}

	return &BillingOverviewResponse{
		TotalMRR:            mrr,
		TotalARR:            mrr * 12,
		ActiveSubscriptions: activeSubscriptions,
		PendingPayments:     pendingInvoices,
		OverduePayments:     overdueInvoices,
		RevenueByMonth:      revenueByMonth,
		RevenueByPlan:       revenueByPlan,
		TopPayingCompanies:  topPayingCompanies,
	}, nil
}

// GetBillingStats retrieves billing statistics
func (s *Service) GetBillingStats(ctx context.Context) (*BillingStatsResponse, error) {
	mrr, err := s.repo.CalculateMRR(ctx)
	if err != nil {
		return nil, err
	}

	activeSubscriptions, err := s.repo.CountActiveSubscriptions(ctx)
	if err != nil {
		return nil, err
	}

	canceledLastMonth, err := s.repo.CountCanceledSubscriptionsLastMonth(ctx)
	if err != nil {
		return nil, err
	}

	pendingInvoices, err := s.repo.CountPendingInvoices(ctx)
	if err != nil {
		return nil, err
	}

	overdueInvoices, err := s.repo.CountOverdueInvoices(ctx)
	if err != nil {
		return nil, err
	}

	totalRevenue, err := s.repo.GetTotalPaidAmount(ctx)
	if err != nil {
		return nil, err
	}

	avgTicket, err := s.repo.GetAverageInvoiceAmount(ctx)
	if err != nil {
		return nil, err
	}

	// Calculate churn rate (canceled in last month / total active at start of month)
	var churnRate float64
	if activeSubscriptions > 0 {
		churnRate = float64(canceledLastMonth) / float64(activeSubscriptions+canceledLastMonth) * 100
	}

	return &BillingStatsResponse{
		MRR:                 mrr,
		ARR:                 mrr * 12,
		ChurnRate:           churnRate,
		ActiveSubscriptions: activeSubscriptions,
		PendingInvoices:     pendingInvoices,
		OverdueInvoices:     overdueInvoices,
		TotalRevenue:        totalRevenue,
		AverageTicket:       avgTicket,
	}, nil
}

// ============================================
// PLANS
// ============================================

// CreatePlan creates a new billing plan
func (s *Service) CreatePlan(ctx context.Context, req CreatePlanRequest) (*PlanResponse, error) {
	plan := &Plan{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Currency:    req.Currency,
		Interval:    req.Interval,
		Features:    req.Features,
		Limits:      req.Limits,
		IsPopular:   req.IsPopular,
		TrialDays:   req.TrialDays,
		Status:      "active",
	}

	if err := s.repo.CreatePlan(ctx, plan); err != nil {
		return nil, err
	}

	return s.planToResponse(plan), nil
}

// GetPlans retrieves all plans
func (s *Service) GetPlans(ctx context.Context, query PlanListQuery) ([]PlanResponse, int64, error) {
	plans, total, err := s.repo.GetPlans(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	var response []PlanResponse
	for _, plan := range plans {
		response = append(response, *s.planToResponse(&plan))
	}

	return response, total, nil
}

// GetPlanByID retrieves a plan by ID
func (s *Service) GetPlanByID(ctx context.Context, id primitive.ObjectID) (*PlanResponse, error) {
	plan, err := s.repo.GetPlanByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.planToResponse(plan), nil
}

// UpdatePlan updates a plan
func (s *Service) UpdatePlan(ctx context.Context, id primitive.ObjectID, req UpdatePlanRequest) error {
	return s.repo.UpdatePlan(ctx, id, req)
}

// DeletePlan soft deletes a plan
func (s *Service) DeletePlan(ctx context.Context, id primitive.ObjectID) error {
	return s.repo.DeletePlan(ctx, id)
}

func (s *Service) planToResponse(plan *Plan) *PlanResponse {
	return &PlanResponse{
		ID:          plan.ID.Hex(),
		Name:        plan.Name,
		Description: plan.Description,
		Price:       plan.Price,
		Currency:    plan.Currency,
		Interval:    plan.Interval,
		Features:    plan.Features,
		Limits:      plan.Limits,
		Status:      plan.Status,
		IsPopular:   plan.IsPopular,
		TrialDays:   plan.TrialDays,
		CreatedAt:   plan.CreatedAt,
		UpdatedAt:   plan.UpdatedAt,
	}
}

// ============================================
// SUBSCRIPTIONS
// ============================================

// CreateSubscription creates a new subscription
func (s *Service) CreateSubscription(ctx context.Context, req CreateSubscriptionRequest) (*SubscriptionResponse, error) {
	companyID, err := primitive.ObjectIDFromHex(req.CompanyID)
	if err != nil {
		return nil, errors.New("invalid company ID")
	}

	planID, err := primitive.ObjectIDFromHex(req.PlanID)
	if err != nil {
		return nil, errors.New("invalid plan ID")
	}

	// Check if company exists
	company, err := s.repo.GetCompanyByID(ctx, companyID)
	if err != nil {
		return nil, errors.New("company not found")
	}

	// Check if plan exists
	plan, err := s.repo.GetPlanByID(ctx, planID)
	if err != nil {
		return nil, err
	}

	// Check for existing active subscription
	existingSub, _ := s.repo.GetSubscriptionByCompanyID(ctx, companyID)
	if existingSub != nil {
		return nil, errors.New("company already has an active subscription")
	}

	now := time.Now()
	periodEnd := now.AddDate(0, 1, 0) // 1 month from now
	if plan.Interval == "yearly" {
		periodEnd = now.AddDate(1, 0, 0) // 1 year from now
	}

	sub := &Subscription{
		CompanyID:          companyID,
		PlanID:             planID,
		Status:             "active",
		StartDate:          now,
		CurrentPeriodStart: now,
		CurrentPeriodEnd:   periodEnd,
		PaymentMethod:      req.PaymentMethod,
		AutoRenew:          req.AutoRenew,
	}

	// Start trial if requested and plan has trial days
	if req.StartTrial && plan.TrialDays > 0 {
		sub.Status = "trialing"
		trialEnd := now.AddDate(0, 0, plan.TrialDays)
		sub.TrialEndDate = &trialEnd
	}

	if err := s.repo.CreateSubscription(ctx, sub); err != nil {
		return nil, err
	}

	return s.subscriptionToResponse(sub, company.Name, plan.Name), nil
}

// GetSubscriptions retrieves subscriptions
func (s *Service) GetSubscriptions(ctx context.Context, query SubscriptionListQuery) ([]SubscriptionResponse, int64, error) {
	subs, total, err := s.repo.GetSubscriptions(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	var response []SubscriptionResponse
	for _, sub := range subs {
		companyName := ""
		planName := ""

		if company, err := s.repo.GetCompanyByID(ctx, sub.CompanyID); err == nil {
			companyName = company.Name
		}
		if plan, err := s.repo.GetPlanByID(ctx, sub.PlanID); err == nil {
			planName = plan.Name
		}

		response = append(response, *s.subscriptionToResponse(&sub, companyName, planName))
	}

	return response, total, nil
}

// GetSubscriptionByID retrieves a subscription by ID
func (s *Service) GetSubscriptionByID(ctx context.Context, id primitive.ObjectID) (*SubscriptionResponse, error) {
	sub, err := s.repo.GetSubscriptionByID(ctx, id)
	if err != nil {
		return nil, err
	}

	companyName := ""
	planName := ""

	if company, err := s.repo.GetCompanyByID(ctx, sub.CompanyID); err == nil {
		companyName = company.Name
	}
	if plan, err := s.repo.GetPlanByID(ctx, sub.PlanID); err == nil {
		planName = plan.Name
	}

	return s.subscriptionToResponse(sub, companyName, planName), nil
}

// UpdateSubscription updates a subscription
func (s *Service) UpdateSubscription(ctx context.Context, id primitive.ObjectID, req UpdateSubscriptionRequest) error {
	return s.repo.UpdateSubscription(ctx, id, req)
}

// CancelSubscription cancels a subscription
func (s *Service) CancelSubscription(ctx context.Context, id primitive.ObjectID, req CancelSubscriptionRequest) error {
	return s.repo.CancelSubscription(ctx, id, req.Reason, req.Immediate)
}

// UpgradeSubscription upgrades/downgrades a subscription to a new plan
func (s *Service) UpgradeSubscription(ctx context.Context, id primitive.ObjectID, req UpgradeSubscriptionRequest) error {
	// Get current subscription
	sub, err := s.repo.GetSubscriptionByID(ctx, id)
	if err != nil {
		return err
	}

	newPlanID, err := primitive.ObjectIDFromHex(req.NewPlanID)
	if err != nil {
		return errors.New("invalid plan ID")
	}

	// Check if new plan exists
	_, err = s.repo.GetPlanByID(ctx, newPlanID)
	if err != nil {
		return err
	}

	// Update subscription with new plan
	planIDStr := req.NewPlanID
	updateReq := UpdateSubscriptionRequest{
		PlanID: &planIDStr,
	}

	// If prorate is true, we would calculate and create a prorated invoice here
	// For now, we just update the plan
	_ = sub // Would be used for proration calculation

	return s.repo.UpdateSubscription(ctx, id, updateReq)
}

func (s *Service) subscriptionToResponse(sub *Subscription, companyName, planName string) *SubscriptionResponse {
	return &SubscriptionResponse{
		ID:                 sub.ID.Hex(),
		CompanyID:          sub.CompanyID.Hex(),
		CompanyName:        companyName,
		PlanID:             sub.PlanID.Hex(),
		PlanName:           planName,
		Status:             sub.Status,
		StartDate:          sub.StartDate,
		EndDate:            sub.EndDate,
		TrialEndDate:       sub.TrialEndDate,
		CurrentPeriodStart: sub.CurrentPeriodStart,
		CurrentPeriodEnd:   sub.CurrentPeriodEnd,
		CanceledAt:         sub.CanceledAt,
		CancelReason:       sub.CancelReason,
		PaymentMethod:      sub.PaymentMethod,
		AutoRenew:          sub.AutoRenew,
		CreatedAt:          sub.CreatedAt,
		UpdatedAt:          sub.UpdatedAt,
	}
}

// ============================================
// INVOICES
// ============================================

// GenerateInvoice generates a new invoice
func (s *Service) GenerateInvoice(ctx context.Context, req GenerateInvoiceRequest) (*InvoiceResponse, error) {
	companyID, err := primitive.ObjectIDFromHex(req.CompanyID)
	if err != nil {
		return nil, errors.New("invalid company ID")
	}

	// Check if company exists
	company, err := s.repo.GetCompanyByID(ctx, companyID)
	if err != nil {
		return nil, errors.New("company not found")
	}

	dueDate, err := time.Parse("2006-01-02", req.DueDate)
	if err != nil {
		return nil, errors.New("invalid due date format (use YYYY-MM-DD)")
	}

	// Calculate amount
	var amount float64
	for i := range req.Items {
		req.Items[i].Total = float64(req.Items[i].Quantity) * req.Items[i].UnitPrice
		amount += req.Items[i].Total
	}

	total := amount + req.Tax

	invoice := &Invoice{
		CompanyID: companyID,
		Amount:    amount,
		Tax:       req.Tax,
		Total:     total,
		Currency:  "BRL",
		Status:    "pending",
		DueDate:   dueDate,
		Items:     req.Items,
		Notes:     req.Notes,
	}

	// Parse subscription ID if provided
	if req.SubscriptionID != "" {
		subID, err := primitive.ObjectIDFromHex(req.SubscriptionID)
		if err == nil {
			invoice.SubscriptionID = subID
		}
	}

	if err := s.repo.CreateInvoice(ctx, invoice); err != nil {
		return nil, err
	}

	return s.invoiceToResponse(invoice, company.Name), nil
}

// GetInvoices retrieves invoices
func (s *Service) GetInvoices(ctx context.Context, query InvoiceListQuery) ([]InvoiceResponse, int64, error) {
	invoices, total, err := s.repo.GetInvoices(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	var response []InvoiceResponse
	for _, invoice := range invoices {
		companyName := ""
		if company, err := s.repo.GetCompanyByID(ctx, invoice.CompanyID); err == nil {
			companyName = company.Name
		}
		response = append(response, *s.invoiceToResponse(&invoice, companyName))
	}

	return response, total, nil
}

// GetInvoiceByID retrieves an invoice by ID
func (s *Service) GetInvoiceByID(ctx context.Context, id primitive.ObjectID) (*InvoiceResponse, error) {
	invoice, err := s.repo.GetInvoiceByID(ctx, id)
	if err != nil {
		return nil, err
	}

	companyName := ""
	if company, err := s.repo.GetCompanyByID(ctx, invoice.CompanyID); err == nil {
		companyName = company.Name
	}

	return s.invoiceToResponse(invoice, companyName), nil
}

// MarkInvoicePaid marks an invoice as paid
func (s *Service) MarkInvoicePaid(ctx context.Context, id primitive.ObjectID, req MarkInvoicePaidRequest) error {
	// Get the invoice
	invoice, err := s.repo.GetInvoiceByID(ctx, id)
	if err != nil {
		return err
	}

	if invoice.Status == "paid" {
		return errors.New("invoice is already paid")
	}

	// Update invoice status
	now := time.Now()
	if err := s.repo.UpdateInvoiceStatus(ctx, id, "paid", &now); err != nil {
		return err
	}

	// Create payment record
	paymentAmount := req.Amount
	if paymentAmount == 0 {
		paymentAmount = invoice.Total
	}

	payment := &Payment{
		InvoiceID:     invoice.ID,
		CompanyID:     invoice.CompanyID,
		Amount:        paymentAmount,
		Currency:      invoice.Currency,
		Method:        req.PaymentMethod,
		Status:        "completed",
		TransactionID: req.TransactionID,
		ProcessedAt:   &now,
	}

	return s.repo.CreatePayment(ctx, payment)
}

func (s *Service) invoiceToResponse(invoice *Invoice, companyName string) *InvoiceResponse {
	return &InvoiceResponse{
		ID:             invoice.ID.Hex(),
		InvoiceNumber:  invoice.InvoiceNumber,
		CompanyID:      invoice.CompanyID.Hex(),
		CompanyName:    companyName,
		SubscriptionID: invoice.SubscriptionID.Hex(),
		Amount:         invoice.Amount,
		Tax:            invoice.Tax,
		Total:          invoice.Total,
		Currency:       invoice.Currency,
		Status:         invoice.Status,
		DueDate:        invoice.DueDate,
		PaidAt:         invoice.PaidAt,
		Items:          invoice.Items,
		Notes:          invoice.Notes,
		CreatedAt:      invoice.CreatedAt,
		UpdatedAt:      invoice.UpdatedAt,
	}
}

// ============================================
// PAYMENTS
// ============================================

// ProcessPayment processes a payment for an invoice
func (s *Service) ProcessPayment(ctx context.Context, req ProcessPaymentRequest) (*PaymentResponse, error) {
	invoiceID, err := primitive.ObjectIDFromHex(req.InvoiceID)
	if err != nil {
		return nil, errors.New("invalid invoice ID")
	}

	// Get the invoice
	invoice, err := s.repo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		return nil, err
	}

	if invoice.Status == "paid" {
		return nil, errors.New("invoice is already paid")
	}

	now := time.Now()
	payment := &Payment{
		InvoiceID:     invoiceID,
		CompanyID:     invoice.CompanyID,
		Amount:        req.Amount,
		Currency:      invoice.Currency,
		Method:        req.Method,
		Status:        "processing",
		TransactionID: req.TransactionID,
	}

	if err := s.repo.CreatePayment(ctx, payment); err != nil {
		return nil, err
	}

	// Simulate payment processing (in real world, this would integrate with payment gateway)
	// For now, we'll mark it as completed immediately
	payment.Status = "completed"
	payment.ProcessedAt = &now
	if err := s.repo.UpdatePaymentStatus(ctx, payment.ID, "completed", &now); err != nil {
		return nil, err
	}

	// Update invoice status to paid
	if req.Amount >= invoice.Total {
		if err := s.repo.UpdateInvoiceStatus(ctx, invoiceID, "paid", &now); err != nil {
			return nil, err
		}
	}

	companyName := ""
	if company, err := s.repo.GetCompanyByID(ctx, invoice.CompanyID); err == nil {
		companyName = company.Name
	}

	return s.paymentToResponse(payment, invoice.InvoiceNumber, companyName), nil
}

// GetPayments retrieves payments
func (s *Service) GetPayments(ctx context.Context, query PaymentListQuery) ([]PaymentResponse, int64, error) {
	payments, total, err := s.repo.GetPayments(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	var response []PaymentResponse
	for _, payment := range payments {
		invoiceNumber := ""
		companyName := ""

		if invoice, err := s.repo.GetInvoiceByID(ctx, payment.InvoiceID); err == nil {
			invoiceNumber = invoice.InvoiceNumber
		}
		if company, err := s.repo.GetCompanyByID(ctx, payment.CompanyID); err == nil {
			companyName = company.Name
		}

		response = append(response, *s.paymentToResponse(&payment, invoiceNumber, companyName))
	}

	return response, total, nil
}

func (s *Service) paymentToResponse(payment *Payment, invoiceNumber, companyName string) *PaymentResponse {
	return &PaymentResponse{
		ID:            payment.ID.Hex(),
		InvoiceID:     payment.InvoiceID.Hex(),
		InvoiceNumber: invoiceNumber,
		CompanyID:     payment.CompanyID.Hex(),
		CompanyName:   companyName,
		Amount:        payment.Amount,
		Currency:      payment.Currency,
		Method:        payment.Method,
		Status:        payment.Status,
		TransactionID: payment.TransactionID,
		FailureReason: payment.FailureReason,
		RefundedAt:    payment.RefundedAt,
		ProcessedAt:   payment.ProcessedAt,
		CreatedAt:     payment.CreatedAt,
		UpdatedAt:     payment.UpdatedAt,
	}
}

// ============================================
// REVENUE REPORT
// ============================================

// GetRevenueReport generates a revenue report
func (s *Service) GetRevenueReport(ctx context.Context, query RevenueReportQuery) (*RevenueReportResponse, error) {
	totalRevenue, err := s.repo.GetTotalPaidAmount(ctx)
	if err != nil {
		return nil, err
	}

	// Get total tax (from paid invoices)
	// For simplicity, we'll calculate tax as a percentage of revenue
	// In a real system, you'd sum the actual tax amounts
	totalTax := totalRevenue * 0.1 // Assume 10% tax rate

	invoicesCount, err := s.repo.CountPaidInvoices(ctx)
	if err != nil {
		return nil, err
	}

	paymentsCount, err := s.repo.CountCompletedPayments(ctx)
	if err != nil {
		return nil, err
	}

	avgInvoice, err := s.repo.GetAverageInvoiceAmount(ctx)
	if err != nil {
		return nil, err
	}

	revenueByPlan, err := s.repo.GetRevenueByPlan(ctx)
	if err != nil {
		return nil, err
	}

	revenueByMonth, err := s.repo.GetRevenueByMonth(ctx)
	if err != nil {
		return nil, err
	}

	revenueByMethod, err := s.repo.GetRevenueByPaymentMethod(ctx)
	if err != nil {
		return nil, err
	}

	topCompanies, err := s.repo.GetTopPayingCompanies(ctx)
	if err != nil {
		return nil, err
	}

	// Build period string
	period := "All time"
	if query.StartDate != "" && query.EndDate != "" {
		period = query.StartDate + " to " + query.EndDate
	} else if query.StartDate != "" {
		period = "From " + query.StartDate
	} else if query.EndDate != "" {
		period = "Until " + query.EndDate
	}

	netRevenue := totalRevenue
	if query.IncludeTax {
		netRevenue = totalRevenue - totalTax
	}

	return &RevenueReportResponse{
		Period:          period,
		TotalRevenue:    totalRevenue,
		TotalTax:        totalTax,
		NetRevenue:      netRevenue,
		InvoicesCount:   invoicesCount,
		PaymentsCount:   paymentsCount,
		AverageInvoice:  avgInvoice,
		RevenueByPlan:   revenueByPlan,
		RevenueByMonth:  revenueByMonth,
		RevenueByMethod: revenueByMethod,
		TopCompanies:    topCompanies,
	}, nil
}
