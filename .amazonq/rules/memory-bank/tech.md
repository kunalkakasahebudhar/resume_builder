# Tech Stack — ResumeForge

## Backend (go_backend/)
- Language: Go 1.22
- Web framework: Gin v1.10.0
- ORM: GORM v1.25 with MySQL driver v1.5.7
- Auth: golang-jwt/jwt v5.2.1
- Password hashing: golang.org/x/crypto
- Config: joho/godotenv v1.5.1
- Validation: go-playground/validator v10
- UUID: google/uuid v1.6.0
- Module name: `resume_builder`

## Frontend Admin (frontend_admin/)
- Language: Dart / Flutter SDK ^3.11.1
- State management: flutter_riverpod ^2.5.1
- Routing: go_router ^14.0.0
- HTTP client: dio ^5.4.0
- Fonts: google_fonts ^6.1.0
- Storage: shared_preferences ^2.2.2
- i18n: intl ^0.19.0
- Platforms: Android, iOS, Web, Windows, macOS, Linux

## Frontend User Side (frontend_userside/)
- Same stack as frontend_admin, plus:
- Animations: lottie ^3.6.1

## Database
- MySQL (default port 3306, DB name: `resume_builder`)

## Environment Config (go_backend/.env)
| Key | Description |
|-----|-------------|
| APP_PORT | Server port (default 8080) |
| APP_ENV | development / production |
| DB_HOST/PORT/USER/PASSWORD/NAME | MySQL connection |
| JWT_SECRET | Signing secret |
| JWT_EXPIRY_HOURS | Access token TTL (default 24h) |
| JWT_REFRESH_EXPIRY_HOURS | Refresh token TTL (default 168h) |
| SMTP_HOST/PORT/USER/PASSWORD/FROM | Email for OTP |
| OTP_EXPIRY_MINUTES | OTP validity (default 10 min) |

## Development Commands
```bash
# Backend
cd go_backend
go run cmd/api/main.go        # run dev server
go build -o bin/api cmd/api/main.go  # build binary
go test ./...                 # run tests

# Flutter (admin or userside)
cd frontend_admin             # or frontend_userside
flutter pub get               # install dependencies
flutter run                   # run on connected device/emulator
flutter build apk             # build Android APK
flutter build web             # build web
```
