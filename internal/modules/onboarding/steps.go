package onboarding

import "time"

// Constantes dos IDs dos steps de onboarding
const (
	StepCreateFirstUnit    = "create_first_unit"
	StepInviteUsers        = "invite_users"
	StepCreateFirstTask    = "create_first_task"
	StepCompleteFirstTask  = "complete_first_task"
	StepConfigureSettings  = "configure_settings"
)

// StepDefinition define a estrutura de um step de onboarding
type StepDefinition struct {
	ID          string
	Name        string
	Description string
	Order       int
	Trigger     string // Descricao do evento que completa automaticamente
}

// DefaultOnboardingSteps retorna os steps padrao de onboarding
func DefaultOnboardingSteps() []StepDefinition {
	return []StepDefinition{
		{
			ID:          StepCreateFirstUnit,
			Name:        "Criar primeira unidade",
			Description: "Crie sua primeira unidade de negocio para comecar a organizar suas tarefas",
			Order:       1,
			Trigger:     "Automatico: quando a primeira unidade e criada via API /admin/units",
		},
		{
			ID:          StepInviteUsers,
			Name:        "Convidar colaboradores",
			Description: "Convide gestores e colaboradores para sua equipe",
			Order:       2,
			Trigger:     "Automatico: quando o primeiro usuario (alem do admin) e criado",
		},
		{
			ID:          StepCreateFirstTask,
			Name:        "Criar primeira tarefa",
			Description: "Crie sua primeira tarefa para comecar a gerenciar prazos",
			Order:       3,
			Trigger:     "Automatico: quando a primeira tarefa e criada via API",
		},
		{
			ID:          StepCompleteFirstTask,
			Name:        "Concluir primeira tarefa",
			Description: "Conclua uma tarefa para ver como funciona o fluxo completo",
			Order:       4,
			Trigger:     "Automatico: quando uma tarefa e marcada como concluida",
		},
		{
			ID:          StepConfigureSettings,
			Name:        "Configurar preferencias",
			Description: "Personalize as configuracoes da sua empresa",
			Order:       5,
			Trigger:     "Manual: usuario marca como concluido ou automatico ao atualizar configuracoes",
		},
	}
}

// CreateOnboardingSteps cria os steps iniciais para uma nova empresa
func CreateOnboardingSteps() []OnboardingStep {
	definitions := DefaultOnboardingSteps()
	steps := make([]OnboardingStep, len(definitions))

	for i, def := range definitions {
		steps[i] = OnboardingStep{
			StepID:      def.ID,
			Name:        def.Name,
			Description: def.Description,
			Order:       def.Order,
			Completed:   false,
			CompletedAt: nil,
			Metadata:    nil,
		}
	}

	return steps
}

// CalculateProgress calcula a porcentagem de progresso baseado nos steps concluidos
func CalculateProgress(steps []OnboardingStep) int {
	if len(steps) == 0 {
		return 0
	}

	completed := 0
	for _, step := range steps {
		if step.Completed {
			completed++
		}
	}

	return (completed * 100) / len(steps)
}

// IsOnboardingComplete verifica se todos os steps foram concluidos
func IsOnboardingComplete(steps []OnboardingStep) bool {
	for _, step := range steps {
		if !step.Completed {
			return false
		}
	}
	return len(steps) > 0
}

// FindStep encontra um step pelo ID
func FindStep(steps []OnboardingStep, stepID string) *OnboardingStep {
	for i := range steps {
		if steps[i].StepID == stepID {
			return &steps[i]
		}
	}
	return nil
}

// MarkStepComplete marca um step como concluido
func MarkStepComplete(steps []OnboardingStep, stepID string, metadata map[string]interface{}) ([]OnboardingStep, bool) {
	for i := range steps {
		if steps[i].StepID == stepID {
			if steps[i].Completed {
				return steps, false // Ja estava completo
			}
			now := time.Now()
			steps[i].Completed = true
			steps[i].CompletedAt = &now
			if metadata != nil {
				steps[i].Metadata = metadata
			}
			return steps, true
		}
	}
	return steps, false
}

// GetStepInfo retorna informacoes sobre um step especifico
func GetStepInfo(stepID string) *StepDefinition {
	for _, def := range DefaultOnboardingSteps() {
		if def.ID == stepID {
			return &def
		}
	}
	return nil
}

// ValidateStepID verifica se um step ID e valido
func ValidateStepID(stepID string) bool {
	return GetStepInfo(stepID) != nil
}
