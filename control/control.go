package control

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"todo-app/auth"
	"todo-app/md"
	"todo-app/mongo"
	"todo-app/utils"

	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"golang.org/x/crypto/bcrypt"
)

func CreateUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Methods", "POST")
	var user md.CreateUser
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		log.Println(err)
	}
	validator := validator.New()
	err = validator.Struct(user)
	if err != nil {
		log.Println(err)
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), 10)
	if err != nil {
		log.Println(err)
		return
	}
	user.Password = string(hashedPassword)
	_, err = mongo.UsersCollection.InsertOne(r.Context(), user)
	if err != nil {
		log.Println(err)
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	fmt.Println("User created successfully")
	response := map[string]string{"message": "User created successfully"}
	json.NewEncoder(w).Encode(response)
}

func LoginUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Methods", "POST")

	var user md.LoginUser
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		log.Println(err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"message": "Invalid request payload"})
		return
	}

	validate := validator.New()
	if err := validate.Struct(user); err != nil {
		log.Println(err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"message": "Validation failed"})
		return
	}

	var dbUser md.CreateUser
	err := mongo.UsersCollection.FindOne(
		r.Context(),
		bson.M{"username": user.UserName},
	).Decode(&dbUser)

	if err != nil {
		log.Println("User not found:", err)
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"message": "User not found"})
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(user.Password)) != nil {
		log.Println("Invalid credentials for user:", user.UserName)
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"message": "Invalid Credentials"})
		return
	}
	accessToken, err := auth.GenerateTokens(dbUser.UserName, w)
	if err != nil {
		log.Println("Error generating tokens:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"message": "Token generation failed"})
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message":     "Login successful",
		"accessToken": accessToken,
	})
}

func CreateTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var task md.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	userName, ok := r.Context().Value(utils.UsernameKey).(string)
	if !ok || userName == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	task.UserName = userName

	_, err := mongo.TasksCollection.InsertOne(r.Context(), task)
	if err != nil {
		http.Error(w, "Failed to create task", http.StatusInternalServerError)
		return
	}
	IncreaseCount(userName)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Task created successfully"})
}

func GetTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userName, ok := r.Context().Value(utils.UsernameKey).(string)

	if !ok || userName == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	cur, err := mongo.TasksCollection.Find(r.Context(), bson.M{"username": userName})
	if err != nil {
		http.Error(w, "Failed to retrieve tasks", http.StatusInternalServerError)
		return
	}
	defer cur.Close(r.Context())

	var tasks []md.Task
	for cur.Next(r.Context()) {
		var task md.Task
		if err := cur.Decode(&task); err != nil {
			http.Error(w, "Failed to decode task", http.StatusInternalServerError)
			return
		}
		tasks = append(tasks, task)
	}

	if err := cur.Err(); err != nil {
		http.Error(w, "Error occurred while iterating tasks", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(tasks)
}

func UpdateTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var updateTask md.UpdateTask
	if err := json.NewDecoder(r.Body).Decode(&updateTask); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	userName, ok := r.Context().Value(utils.UsernameKey).(string)
	if !ok || userName == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	filter := bson.M{"username": userName, "taskname": updateTask.TaskName}
	updateFields := bson.M{}

	// Only update new task name if provided
	if strings.TrimSpace(updateTask.NewTaskName) != "" {
		updateFields["taskname"] = strings.TrimSpace(updateTask.NewTaskName)
	}

	// Only update due date if provided
	if strings.TrimSpace(updateTask.DueDate) != "" {
		updateFields["duedate"] = strings.TrimSpace(updateTask.DueDate)
	}
	update := bson.M{"$set": updateFields}
	res, err := mongo.TasksCollection.UpdateOne(r.Context(), filter, update)
	if err != nil {
		http.Error(w, "Failed to update task", http.StatusInternalServerError)
		return
	}
	if res.MatchedCount == 0 {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Task updated successfully"})
}

func MarkTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var markTask md.MarkTask
	if err := json.NewDecoder(r.Body).Decode(&markTask); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	userName, ok := r.Context().Value(utils.UsernameKey).(string)
	if !ok || userName == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	filter := bson.M{"username": userName, "taskname": markTask.TaskName}
	update := bson.M{"$set": bson.M{"isdone": markTask.IsDone}}

	_, err := mongo.TasksCollection.UpdateOne(r.Context(), filter, update)
	if err != nil {
		http.Error(w, "Failed to update task", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Task Status Updated"})
}

func DeleteTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var task md.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	userName, ok := r.Context().Value(utils.UsernameKey).(string)
	if !ok || userName == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	filter := bson.M{"username": userName, "taskname": task.TaskName}
	_, err := mongo.TasksCollection.DeleteOne(r.Context(), filter)
	if err != nil {
		http.Error(w, "Failed to delete task", http.StatusInternalServerError)
		return
	}

	DecreaseCount(userName)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Task deleted successfully"})
}
func IncreaseCount(userName string) {
	filter := bson.M{"username": userName}
	update := bson.M{
		"$inc": bson.M{"tasks": 1},
	}
	mongo.UsersCollection.UpdateOne(context.Background(), filter, update)
	log.Printf("Count updated for user: %s", userName)
}
func DecreaseCount(userName string) {
	filter := bson.M{"username": userName}
	update := bson.M{
		"$inc": bson.M{"tasks": -1}, //decrement the task number for user
	}
	mongo.UsersCollection.UpdateOne(context.Background(), filter, update)
	log.Printf("Count updated for user: %s", userName)
}
func CheckForError(err error) {
	if err != nil {
		log.Panicln("Fatal error:", err)
	}
}
func RefreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	// Get refresh token from cookie
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		log.Println("Refresh token missing:", err)
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"message": "Unauthorized"})
		return
	}

	// Validate refresh token
	token, err := auth.ValidateRefreshToken(cookie.Value)
	if err != nil || !token.Valid {
		log.Println("Invalid refresh token:", err)
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"message": "Unauthorized"})
		return
	}

	// Extract username claim
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || claims["username"] == nil {
		log.Println("Invalid token claims")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"message": "Unauthorized"})
		return
	}
	username := claims["username"].(string)

	// Generate new tokens (rotating refresh token)
	newAccess, err := auth.GenerateTokens(username, w)
	if err != nil {
		log.Println("Error generating new tokens:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"message": "Token generation failed"})
		return
	}

	// Return new access token
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message":     "Token refreshed",
		"accessToken": newAccess,
	})
}
