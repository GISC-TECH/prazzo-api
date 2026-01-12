package onboarding

// Constantes dos IDs dos planos
const (
	PlanBasic      = "basic"
	PlanPro        = "pro"
	PlanEnterprise = "enterprise"
)

// DefaultTrialDays define o numero de dias do trial padrao
const DefaultTrialDays = 14

// TrialExpiringDays define quantos dias antes do vencimento para notificar
const TrialExpiringDays = 3

// AvailablePlans retorna todos os planos disponiveis
func AvailablePlans() []Plan {
	return []Plan{
		{
			ID:           PlanBasic,
			Name:         "Basic",
			Description:  "Ideal para pequenas empresas com ate 10 colaboradores",
			MonthlyPrice: 99.90,
			MaxUsers:     10,
			MaxUnits:     3,
			MaxTasks:     100,
			MaxStorageMB: 1024, // 1GB
			Features: []string{
				"Gestao de tarefas",
				"Ate 3 unidades",
				"Ate 10 usuarios",
				"Suporte por email",
				"Relatorios basicos",
			},
		},
		{
			ID:           PlanPro,
			Name:         "Pro",
			Description:  "Para empresas em crescimento com necessidades avancadas",
			MonthlyPrice: 199.90,
			MaxUsers:     50,
			MaxUnits:     10,
			MaxTasks:     500,
			MaxStorageMB: 5120, // 5GB
			Features: []string{
				"Tudo do Basic",
				"Ate 10 unidades",
				"Ate 50 usuarios",
				"Suporte prioritario",
				"Relatorios avancados",
				"API access",
				"Integracao com calendarios",
			},
		},
		{
			ID:           PlanEnterprise,
			Name:         "Enterprise",
			Description:  "Solucao completa para grandes empresas",
			MonthlyPrice: 499.90,
			MaxUsers:     -1, // Ilimitado
			MaxUnits:     -1, // Ilimitado
			MaxTasks:     -1, // Ilimitado
			MaxStorageMB: 51200, // 50GB
			Features: []string{
				"Tudo do Pro",
				"Usuarios ilimitados",
				"Unidades ilimitadas",
				"Tarefas ilimitadas",
				"Suporte 24/7",
				"Gerente de conta dedicado",
				"SLA garantido",
				"SSO/SAML",
				"Auditoria avancada",
				"Personalizacao de marca",
			},
		},
	}
}

// GetPlanByID retorna um plano pelo ID
func GetPlanByID(planID string) *Plan {
	for _, plan := range AvailablePlans() {
		if plan.ID == planID {
			return &plan
		}
	}
	return nil
}

// ValidatePlanID verifica se um plan ID e valido
func ValidatePlanID(planID string) bool {
	return GetPlanByID(planID) != nil
}

// GetPlanLimits retorna os limites de um plano
func GetPlanLimits(planID string) (maxUsers, maxUnits, maxTasks, maxStorageMB int) {
	plan := GetPlanByID(planID)
	if plan == nil {
		// Retorna limites do plano basic como fallback
		plan = GetPlanByID(PlanBasic)
	}
	return plan.MaxUsers, plan.MaxUnits, plan.MaxTasks, plan.MaxStorageMB
}
