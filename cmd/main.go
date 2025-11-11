// package main

// import (
//     "fmt"
//     "log"
//     "net/http"
//     "os"

//     "github.com/gorilla/mux"

//     "pemrograman_fungsional/internal/config"
//     "pemrograman_fungsional/internal/handler"
//     "pemrograman_fungsional/internal/jwt"
//     "pemrograman_fungsional/internal/middleware"
//     "pemrograman_fungsional/internal/repository"
//     "pemrograman_fungsional/internal/service"
// )

// func main() {
//     config.ConnectDB()

//     repo := &repository.MySQLUserRepo{DB: config.DB}
//     userSvc := service.NewUserService(repo)
//     jwtSvc := jwt.NewJWTService()

//     userH := handler.NewUserHandler(userSvc)
//     authH := handler.NewAuthHandler(userSvc, jwtSvc)

//     r := mux.NewRouter()

//     // ---------- ROUTE PUBLIK ----------
//     r.HandleFunc("/register", authH.Register).Methods("POST")
//     r.HandleFunc("/login", authH.Login).Methods("POST")

//     // ---------- ROUTE YANG BUTUH TOKEN ----------
//     api := r.PathPrefix("/api").Subrouter()
//     api.Use(middleware.AuthMiddleware(jwtSvc))

//     api.HandleFunc("/users", userH.GetAll).Methods("GET")
//     api.HandleFunc("/users/{id}", userH.GetByID).Methods("GET")
//     api.HandleFunc("/users/{id}", userH.Update).Methods("PUT")
//     api.HandleFunc("/users/{id}", userH.Delete).Methods("DELETE")

//     port := os.Getenv("APP_PORT")
//     if port == "" {
//         port = "8080"
//     }

//     fmt.Println("🚀 Server berjalan di http://localhost:" + port)
//     log.Fatal(http.ListenAndServe(":"+port, r))
// }

package main

import (
    "fmt"
    "log"
    "net/http"
    "os"

    "github.com/gorilla/mux"
    "pemrograman_fungsional/internal/config"
    "pemrograman_fungsional/internal/handler"
    "pemrograman_fungsional/internal/jwt"
    "pemrograman_fungsional/internal/middleware"
    "pemrograman_fungsional/internal/repository"
    "pemrograman_fungsional/internal/service"
)

func main() {
    config.ConnectDB()

    repo := &repository.MySQLUserRepo{DB: config.DB}
    userSvc := service.NewUserService(repo)
    jwtSvc := jwt.NewJWTService()

    userH := handler.NewUserHandler(userSvc)
    authH := handler.NewAuthHandler(userSvc, jwtSvc)

    r := mux.NewRouter()

	// Route publik
	r.HandleFunc("/register", authH.Register).Methods("POST")
	r.HandleFunc("/login", authH.Login).Methods("POST")

	// Subrouter khusus yang butuh token
	protected := r.NewRoute().Subrouter()
	protected.Use(middleware.AuthMiddleware(jwtSvc))

	protected.HandleFunc("/users", userH.GetAll).Methods("GET")
	protected.HandleFunc("/users/{id}", userH.GetByID).Methods("GET")
	protected.HandleFunc("/users/{id}", userH.Update).Methods("PUT")
	protected.HandleFunc("/users/{id}", userH.Delete).Methods("DELETE")


    port := os.Getenv("APP_PORT")
    if port == "" {
        port = "8080"
    }

    fmt.Println("🚀 Server berjalan di http://localhost:" + port)
    log.Fatal(http.ListenAndServe(":"+port, r))
}
