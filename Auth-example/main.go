// package main



// import (
//     "auth-example/handlers"
//     "auth-example/models"
//     "github.com/gorilla/mux"
//     "gorm.io/driver/sqlite"
//     "gorm.io/gorm"
//     "log"
//     "net/http"
// )

// var DB *gorm.DB

// func main() {
//     var err error
//     DB, err = gorm.Open(sqlite.Open("users.db"), &gorm.Config{})
//     if err != nil {
//         log.Fatal("Failed to connect database:", err)
//     }

//     DB.AutoMigrate(&models.User{})

//     r := mux.NewRouter()

//     r.HandleFunc("/signup", handlers.SignUp).Methods("POST")
//     r.HandleFunc("/login", handlers.Login).Methods("POST")

//     r.Handle("/protected", handlers.AuthMiddleware(http.HandlerFunc(handlers.ProtectedRoute))).Methods("GET")

//     log.Println("Server running at :8080")
//     http.ListenAndServe(":8080", r)
// }

package handlers

import (
    "net/http"
)

func SignUp(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("Signup endpoint"))
}

func Login(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("Login endpoint"))
}

func ProtectedRoute(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("Protected endpoint"))
}

func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Dummy middleware for demonstration
        next.ServeHTTP(w, r)
    })
}