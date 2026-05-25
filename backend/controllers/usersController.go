package controllers

import (
	"api-handler/initializers"
	"api-handler/models"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func Signup(c *gin.Context) {
	//get the email
	var Body struct {
		Email    string
		Password string
		Role     string
	}

	if c.Bind(&Body) != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to read the user",
		})

		return
	}
	//hash the passwd
	hash, err := bcrypt.GenerateFromPassword([]byte(Body.Password), 10)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to hash the password",
		})

		return
	}
	//create the user
	user := models.User{Email: Body.Email, Password: string(hash), Role: Body.Role}
	result := initializers.DB.Create(&user)

	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to create user",
		})

		return
	}
	//respond
	c.JSON(http.StatusCreated, gin.H{
		"response": "User succesfully registered",
	})
}

func Login(c *gin.Context) {
	//get email and pass

	var Body struct {
		Email    string
		Password string
	}

	if c.Bind(&Body) != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to read the user",
		})

		return
	}
	//lookup user
	var user models.User
	initializers.DB.First(&user, "email = ?", Body.Email)

	if user.ID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Email",
		})

		return
	}
	//compare pass with hash
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(Body.Password))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Incorrect password",
		})

		return
	}
	//generate jwt token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  user.ID,
		"role": user.Role,
		"exp":  time.Now().Add(time.Hour / 2).Unix(),
	})

	// Sign and get the complete encoded token as a string using the secret
	tokenString, err := token.SignedString([]byte(os.Getenv("SECRET")))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Cant create token",
		})

		return
	}
	//send it back
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("Authorization", tokenString, 1800, "", "", false, true)
	c.JSON(http.StatusAccepted, gin.H{})
}

func Validate(c *gin.Context) {
	user, _ := c.Get("user")
	c.JSON(http.StatusOK, gin.H{
		"message": user,
	})
}
