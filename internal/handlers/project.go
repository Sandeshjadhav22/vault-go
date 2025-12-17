package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"apikey-vault-go/internal/config"
	"apikey-vault-go/internal/database"
	"apikey-vault-go/internal/middleware"
	"apikey-vault-go/internal/models"
	"apikey-vault-go/internal/utils"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CreateProjectRequest struct {
	ProjectName string `json:"projectName"`
}

type AddAPIKeyRequest struct {
	Name   string `json:"name"`
	APIKey string `json:"apiKey"`
}

type APIKeyResponse struct {
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

type ProjectResponse struct {
	ID      string           `json:"id"`
	Name    string           `json:"projectName"`
	APIKeys []APIKeyResponse `json:"apiKeys"`
}



func CreateProject(w http.ResponseWriter, r *http.Request) {
	var req CreateProjectRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.ProjectName == "" {
		http.Error(w, "Project name required", http.StatusBadRequest)
		return
	}

	
	userIDStr := r.Context().Value(middleware.UserIDKey).(string)
	userID, _ := primitive.ObjectIDFromHex(userIDStr)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	project := models.Project{
		ID:        primitive.NewObjectID(),
		Project:   req.ProjectName,
		UserID:    userID,
		APIKeys:   []models.APIKey{},
		CreatedAt: time.Now(),
	}

	projectCollection := database.DB.Collection("projects")
	userCollection := database.DB.Collection("users")

	
	_, err := projectCollection.InsertOne(ctx, project)
	if err != nil {
		http.Error(w, "Failed to create project", http.StatusInternalServerError)
		return
	}

	
	_, err = userCollection.UpdateOne(
		ctx,
		bson.M{"_id": userID},
		bson.M{"$push": bson.M{"projects": project.ID}},
	)

	if err != nil {
		http.Error(w, "Failed to update user projects", http.StatusInternalServerError)
		return
	}

	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Project created successfully",
		"project": map[string]string{
			"id":          project.ID.Hex(),
			"projectName": project.Project,
		},
	})
}

func AddAPIKey(w http.ResponseWriter, r *http.Request) {
	var req AddAPIKeyRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name == "" || req.APIKey == "" {
		http.Error(w, "Name and apiKey required", http.StatusBadRequest)
		return
	}

	
	userIDStr := r.Context().Value(middleware.UserIDKey).(string)
	userID, _ := primitive.ObjectIDFromHex(userIDStr)

	
	params := mux.Vars(r)
	projectID, err := primitive.ObjectIDFromHex(params["projectId"])
	if err != nil {
		http.Error(w, "Invalid project ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	projectCollection := database.DB.Collection("projects")

	
	var project models.Project
	err = projectCollection.FindOne(ctx, bson.M{
		"_id":  projectID,
		"user": userID,
	}).Decode(&project)

	if err != nil {
		http.Error(w, "Project not found", http.StatusNotFound)
		return
	}


	encryptedKey, iv, err := utils.Encrypt(
		req.APIKey,
		[]byte(config.Get("ENCRYPTION_KEY")),
	)

	if err != nil {
		http.Error(w, "Encryption failed", http.StatusInternalServerError)
		return
	}

	apiKey := models.APIKey{
		Name:         req.Name,
		EncryptedKey: encryptedKey,
		IV:           iv,
		CreatedAt:    time.Now(),
	}


	_, err = projectCollection.UpdateOne(
		ctx,
		bson.M{"_id": projectID},
		bson.M{"$push": bson.M{"apikeys": apiKey}},
	)

	if err != nil {
		http.Error(w, "Failed to store API key", http.StatusInternalServerError)
		return
	}


	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "API key stored securely",
	})
}

func ListProjects(w http.ResponseWriter, r *http.Request) {
	
	userIDStr := r.Context().Value(middleware.UserIDKey).(string)
	userID, _ := primitive.ObjectIDFromHex(userIDStr)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	projectCollection := database.DB.Collection("projects")

	cursor, err := projectCollection.Find(ctx, bson.M{
		"user": userID,
	})
	if err != nil {
		http.Error(w, "Failed to fetch projects", http.StatusInternalServerError)
		return
	}
	defer cursor.Close(ctx)

	var response []ProjectResponse

	for cursor.Next(ctx) {
		var project models.Project
		if err := cursor.Decode(&project); err != nil {
			continue
		}

		
		var apiKeys []APIKeyResponse
		for _, key := range project.APIKeys {
			apiKeys = append(apiKeys, APIKeyResponse{
				Name:      key.Name,
				CreatedAt: key.CreatedAt,
			})
		}

		response = append(response, ProjectResponse{
			ID:      project.ID.Hex(),
			Name:    project.Project,
			APIKeys: apiKeys,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"projects": response,
	})
}

func DeleteAPIKey(w http.ResponseWriter, r *http.Request) {

	userIDStr := r.Context().Value(middleware.UserIDKey).(string)
	userID, _ := primitive.ObjectIDFromHex(userIDStr)

	params := mux.Vars(r)
	projectID, err := primitive.ObjectIDFromHex(params["projectId"])
	if err != nil {
		http.Error(w, "Invalid project ID", http.StatusBadRequest)
		return
	}

	keyName := params["keyName"]
	if keyName == "" {
		http.Error(w, "API key name required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	projectCollection := database.DB.Collection("projects")

	
	result, err := projectCollection.UpdateOne(
		ctx,
		bson.M{
			"_id":  projectID,
			"user": userID,
		},
		bson.M{
			"$pull": bson.M{
				"apikeys": bson.M{"name": keyName},
			},
		},
	)

	if err != nil {
		http.Error(w, "Failed to delete API key", http.StatusInternalServerError)
		return
	}

	if result.MatchedCount == 0 {
		http.Error(w, "Project or API key not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "API key deleted successfully",
	})
}

func DeleteProject(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.Context().Value(middleware.UserIDKey).(string)
	userID, _ := primitive.ObjectIDFromHex(userIDStr)

	params := mux.Vars(r)
	projectID, err := primitive.ObjectIDFromHex(params["projectId"])
	if err != nil {
		http.Error(w, "Invalid project ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	projectCollection := database.DB.Collection("projects")
	userCollection := database.DB.Collection("users")

	
	res, err := projectCollection.DeleteOne(ctx, bson.M{
		"_id":  projectID,
		"user": userID,
	})

	if err != nil {
		http.Error(w, "Failed to delete project", http.StatusInternalServerError)
		return
	}

	if res.DeletedCount == 0 {
		http.Error(w, "Project not found", http.StatusNotFound)
		return
	}

	
	_, _ = userCollection.UpdateOne(
		ctx,
		bson.M{"_id": userID},
		bson.M{"$pull": bson.M{"projects": projectID}},
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Project deleted successfully",
	})
}

func DecryptAPIKey(w http.ResponseWriter, r *http.Request) {
	// 🔐 Get userId
	userIDStr := r.Context().Value(middleware.UserIDKey).(string)
	userID, _ := primitive.ObjectIDFromHex(userIDStr)

	params := mux.Vars(r)
	projectID, err := primitive.ObjectIDFromHex(params["projectId"])
	if err != nil {
		http.Error(w, "Invalid project ID", http.StatusBadRequest)
		return
	}

	keyName := params["keyName"]
	if keyName == "" {
		http.Error(w, "API key name required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	projectCollection := database.DB.Collection("projects")

	var project models.Project
	err = projectCollection.FindOne(ctx, bson.M{
		"_id":  projectID,
		"user": userID,
	}).Decode(&project)

	if err != nil {
		http.Error(w, "Project not found", http.StatusNotFound)
		return
	}

	
	var encryptedKey *models.APIKey
	for _, k := range project.APIKeys {
		if k.Name == keyName {
			encryptedKey = &k
			break
		}
	}

	if encryptedKey == nil {
		http.Error(w, "API key not found", http.StatusNotFound)
		return
	}

	
	plainKey, err := utils.Decrypt(
		encryptedKey.EncryptedKey,
		encryptedKey.IV,
		[]byte(config.Get("ENCRYPTION_KEY")),
	)

	if err != nil {
		http.Error(w, "Decryption failed", http.StatusInternalServerError)
		return
	}

	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"name":   encryptedKey.Name,
		"apiKey": plainKey,
	})
}
