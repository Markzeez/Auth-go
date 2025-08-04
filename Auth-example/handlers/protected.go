package handlers

import (
    "net/http"
)

func ProtectedRoute(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("You are authorized!"))
}
