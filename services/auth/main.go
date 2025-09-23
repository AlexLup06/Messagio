package main

import (
	"log"

	"messaging-app/auth/backend"
)

func main() {
	if err := backend.RealMain(); err != nil {
		log.Fatal(err)
	}
}

// package main
//
// import (
//     "log"
//     "net/http"
//     "os"
//     "time"
//
//     "github.com/gin-gonic/gin"
//     "github.com/golang-jwt/jwt/v5"
//     "golang.org/x/crypto/bcrypt"
//     "gorm.io/driver/postgres"
//     "gorm.io/gorm"
// )
//
// type User struct {
//     ID           uint   `gorm:"primaryKey"`
//     Username     string `gorm:"uniqueIndex;not null"`
//     PasswordHash string `gorm:"not null"`
// }
//
// var (
//     jwtSecret []byte
//     db        *gorm.DB
// )
//
// func main() {
//     secret := os.Getenv("JWT_SECRET")
//     if secret == "" { log.Fatal("JWT_SECRET is required") }
//     jwtSecret = []byte(secret)
//
//     dsn := os.Getenv("DATABASE_DSN")
//     if dsn == "" { log.Fatal("DATABASE_DSN is required") }
//
//     var err error
//     db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
//     if err != nil { log.Fatal(err) }
//
//     if err := db.AutoMigrate(&User{}); err != nil { log.Fatal(err) }
//
//     r := gin.Default()
//
//     // Register
//     r.POST("/api/register", func(c *gin.Context) {
//         var req struct{ Username, Password string }
//         if err := c.BindJSON(&req); err != nil || req.Username == "" || req.Password == "" {
//             c.JSON(http.StatusBadRequest, gin.H{"error":"username and password required"}); return
//         }
//         hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
//         if err != nil { c.JSON(500, gin.H{"error":"hash"}); return }
//         u := User{Username: req.Username, PasswordHash: string(hash)}
//         if err := db.Create(&u).Error; err != nil { c.JSON(409, gin.H{"error":"username taken"}); return }
//         c.Status(201)
//     })
//
//     // Login
//     r.POST("/api/login", func(c *gin.Context) {
//         var req struct{ Username, Password string }
//         if err := c.BindJSON(&req); err != nil || req.Username == "" || req.Password == "" {
//             c.JSON(http.StatusBadRequest, gin.H{"error": "username and password required"}); return
//         }
//         var u User
//         if err := db.Where("username = ?", req.Username).First(&u).Error; err != nil {
//             c.JSON(401, gin.H{"error":"invalid credentials"}); return
//         }
//         if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)); err != nil {
//             c.JSON(401, gin.H{"error":"invalid credentials"}); return
//         }
//         token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
//             "sub": u.Username,
//             "exp": time.Now().Add(12 * time.Hour).Unix(),
//         })
//         s, err := token.SignedString(jwtSecret)
//         if err != nil { c.JSON(500, gin.H{"error":"sign failed"}); return }
//         c.JSON(200, gin.H{"token": s})
//     })
//
//     port := getenv("PORT", "8081")
//     log.Printf("auth listening on :%s", port)
//     if err := r.Run(":"+port); err != nil { log.Fatal(err) }
// }
//
// func getenv(k, d string) string { if v := os.Getenv(k); v != "" { return v }; return d }
