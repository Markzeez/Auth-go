package handlers

import (
    "models"
    "encoding/json"
    "github.com/golang-jwt/jwt/v5"
    "gorm.io/gorm"
    "net/http"
    "time"
    "golang.org/x/crypto/bcrypt"
)

var jwtKey = []byte("your_secret_key")
var DB *gorm.DB

func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
    return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
    return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func SignUp(w http.ResponseWriter, r *http.Request) {
    var user models.User
    json.NewDecoder(r.Body).Decode(&user)

    hashedPassword, _ := HashPassword(user.Password)
    user.Password = hashedPassword

    DB.Create(&user)
    w.WriteHeader(http.StatusCreated)
}

func Login(w http.ResponseWriter, r *http.Request) {
    var input models.User
    json.NewDecoder(r.Body).Decode(&input)

    var user models.User
    DB.Where("email = ?", input.Email).First(&user)

    if user.ID == 0 || !CheckPasswordHash(input.Password, user.Password) {
        http.Error(w, "Invalid credentials", http.StatusUnauthorized)
        return
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "user_id": user.ID,
        "exp":     time.Now().Add(time.Hour * 24).Unix(),
    })

    tokenString, _ := token.SignedString(jwtKey)

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"token": tokenString})
}
