package constant

const PORT = "PORT"

const (
	DB_HOST     = "DB_HOST"
	DB_PORT     = "DB_PORT"
	DB_USERNAME = "DB_USERNAME"
	DB_PASSWORD = "DB_PASSWORD"
	DB_NAME     = "DB_NAME"
)

const (
	JWT_EXPIRE_DURATION = "JWT_EXPIRE_DURATION"
	JWT_SECRET_KEY      = "JWT_SECRET_KEY"
)

const (
	ADMIN_USERNAME = "ADMIN_USERNAME"
	ADMIN_EMAIL    = "ADMIN_EMAIL"
	ADMIN_PASSWORD = "ADMIN_PASSWORD"
	ADMIN_ADDRESS  = "ADMIN_ADDRESS"
)

const (
	CLOUDINARY_URL       = "CLOUDINARY_URL"
	CORS_ALLOWED_ORIGINS = "CORS_ALLOWED_ORIGINS"
)

var ALLOWED_EXTENSIONS map[string]bool = map[string]bool{
	".png":  true,
	".jpg":  true,
	".jpeg": true,
}

const (
	RESOURCE_IMAGE = "image"
)
