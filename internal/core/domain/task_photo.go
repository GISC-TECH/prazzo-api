package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TaskPhoto representa uma foto enviada como comprovação de uma tarefa
type TaskPhoto struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time         `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`

	// URL da foto
	URL string `bson:"url" json:"url"`

	// Informações do arquivo
	FileName string `bson:"file_name,omitempty" json:"file_name"`
	FileSize int64  `bson:"file_size,omitempty" json:"file_size"` // em bytes
	MimeType string `bson:"mime_type,omitempty" json:"mime_type"`

	// Relacionamentos
	ExecutionID primitive.ObjectID `bson:"execution_id" json:"execution_id"`
	Execution   *TaskExecution     `bson:"execution,omitempty" json:"execution,omitempty"`

	UploadedByID primitive.ObjectID `bson:"uploaded_by_id" json:"uploaded_by_id"`
	UploadedBy   *User              `bson:"uploaded_by,omitempty" json:"uploaded_by,omitempty"`
}

// CollectionName especifica o nome da coleção
func (TaskPhoto) CollectionName() string {
	return "task_photos"
}

// IsDeleted verifica se a foto foi deletada
func (tp *TaskPhoto) IsDeleted() bool {
	return tp.DeletedAt != nil
}
