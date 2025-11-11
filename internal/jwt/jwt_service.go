package jwt

import (
    "fmt"
    "os"
    "strconv"
    "time"

    "github.com/golang-jwt/jwt/v5"
)

type JWTService struct {
    secret         string
    expireMinutes  int
}

func NewJWTService() *JWTService {
    sec := os.Getenv("JWT_SECRET")
    if sec == "" {
        sec = "secret_dev"
    }

    em := os.Getenv("JWT_EXPIRE_MINUTES")
    minutes, _ := strconv.Atoi(em)
    if minutes == 0 {
        minutes = 60
    }

    return &JWTService{
        secret:        sec,
        expireMinutes: minutes,
    }
}

type JwtClaims struct {
    UserID int `json:"user_id"`
    jwt.RegisteredClaims
}

func (j *JWTService) GenerateToken(userID int) (string, error) {
    exp := time.Now().Add(time.Duration(j.expireMinutes) * time.Minute)
    claims := JwtClaims{
        UserID: userID,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(exp),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            Issuer:    "pemrograman_fungsional_api",
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(j.secret))
}

func (j *JWTService) ValidateToken(tokenString string) (*JwtClaims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &JwtClaims{}, func(t *jwt.Token) (interface{}, error) {
        if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method")
        }
        return []byte(j.secret), nil
    })

    if err != nil {
        return nil, err
    }

    if claims, ok := token.Claims.(*JwtClaims); ok && token.Valid {
        return claims, nil
    }

    return nil, fmt.Errorf("token tidak valid")
}
