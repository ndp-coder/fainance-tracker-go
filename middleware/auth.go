package middleware

import(
	"github.com/golang-jwt/jwt/v5"
	"fmt"
	"time" 
)




	
var jwtKey = []byte("my_super_secret_key") 

type Claims struct {	
	Email string `json:"email"`
	jwt.RegisteredClaims 
}

func GenerateToken(email string) (string, error) {

	expirationTime := time.Now().Add(128 * time.Hour) 
	claims := &Claims{
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtKey)
}



func VerifyToken(tokenString string) (*Claims, error) {
	claims := &Claims{}	
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return jwtKey, nil
	})

	if err != nil {
		return nil, err
	}	

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil 
}	





