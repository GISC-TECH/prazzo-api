package settings

// GlobalSettingsResponse represents all global settings
type GlobalSettingsResponse struct {
	SMTP        SMTPSettings        `json:"smtp"`
	APIKeys     APIKeysSettings     `json:"api_keys"`
	Limits      LimitsSettings      `json:"limits"`
	Maintenance MaintenanceSettings `json:"maintenance"`
}

// SMTPSettings represents email configuration
type SMTPSettings struct {
	Host     string `json:"host" bson:"host"`
	Port     int    `json:"port" bson:"port"`
	Username string `json:"username" bson:"username"`
	Password string `json:"password,omitempty" bson:"password"`
	FromName string `json:"from_name" bson:"from_name"`
	FromEmail string `json:"from_email" bson:"from_email"`
	Enabled  bool   `json:"enabled" bson:"enabled"`
}

// UpdateSMTPRequest represents request to update SMTP settings
type UpdateSMTPRequest struct {
	Host     string `json:"host" binding:"required"`
	Port     int    `json:"port" binding:"required"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password"`
	FromName string `json:"from_name" binding:"required"`
	FromEmail string `json:"from_email" binding:"required,email"`
	Enabled  bool   `json:"enabled"`
}

// APIKeysSettings represents third-party API keys
type APIKeysSettings struct {
	AWSAccessKey    string `json:"aws_access_key,omitempty" bson:"aws_access_key"`
	AWSSecretKey    string `json:"aws_secret_key,omitempty" bson:"aws_secret_key"`
	S3Bucket        string `json:"s3_bucket" bson:"s3_bucket"`
	StripeSecretKey string `json:"stripe_secret_key,omitempty" bson:"stripe_secret_key"`
	StripePublicKey string `json:"stripe_public_key" bson:"stripe_public_key"`
	GoogleMapsKey   string `json:"google_maps_key,omitempty" bson:"google_maps_key"`
}

// UpdateAPIKeysRequest represents request to update API keys
type UpdateAPIKeysRequest struct {
	AWSAccessKey    string `json:"aws_access_key"`
	AWSSecretKey    string `json:"aws_secret_key"`
	S3Bucket        string `json:"s3_bucket"`
	StripeSecretKey string `json:"stripe_secret_key"`
	StripePublicKey string `json:"stripe_public_key"`
	GoogleMapsKey   string `json:"google_maps_key"`
}

// LimitsSettings represents default limits for new companies
type LimitsSettings struct {
	DefaultMaxUsers   int   `json:"default_max_users" bson:"default_max_users"`
	DefaultMaxUnits   int   `json:"default_max_units" bson:"default_max_units"`
	DefaultMaxTasks   int   `json:"default_max_tasks" bson:"default_max_tasks"`
	DefaultMaxStorage int64 `json:"default_max_storage_mb" bson:"default_max_storage_mb"`
}

// UpdateLimitsRequest represents request to update limits
type UpdateLimitsRequest struct {
	DefaultMaxUsers   int   `json:"default_max_users" binding:"required"`
	DefaultMaxUnits   int   `json:"default_max_units" binding:"required"`
	DefaultMaxTasks   int   `json:"default_max_tasks" binding:"required"`
	DefaultMaxStorage int64 `json:"default_max_storage_mb" binding:"required"`
}

// MaintenanceSettings represents maintenance mode configuration
type MaintenanceSettings struct {
	Enabled bool   `json:"enabled" bson:"enabled"`
	Message string `json:"message" bson:"message"`
}

// UpdateMaintenanceRequest represents request to update maintenance mode
type UpdateMaintenanceRequest struct {
	Enabled bool   `json:"enabled"`
	Message string `json:"message"`
}
