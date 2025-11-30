package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type GameConfig struct {
	ID            string  `bson:"_id,omitempty" json:"id,omitempty"`
	BaseHP        int     `bson:"baseHp" json:"baseHp"`
	BaseAttack    int     `bson:"baseAttack" json:"baseAttack"`
	ExpMultiplier float64 `bson:"expMultiplier" json:"expMultiplier"`
	DropRate      float64 `bson:"dropRate" json:"dropRate"`
}

var (
	client *mongo.Client
	coll   *mongo.Collection
)

func getConfigHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var cfg GameConfig
	err := coll.FindOne(ctx, bson.M{"_id": "global"}).Decode(&cfg)
	if err == mongo.ErrNoDocuments {
		cfg = GameConfig{
			ID:            "global",
			BaseHP:        100,
			BaseAttack:    10,
			ExpMultiplier: 1.0,
			DropRate:      0.1,
		}
		_, err := coll.InsertOne(ctx, cfg)
		if err != nil {
			http.Error(w, "failed to init config", http.StatusInternalServerError)
			return
		}
	} else if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cfg)
}

func updateConfigHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var cfg GameConfig
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	cfg.ID = "global"

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	_, err := coll.ReplaceOne(
		ctx,
		bson.M{"_id": "global"},
		cfg,
		options.Replace().SetUpsert(true),
	)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cfg)
}

func main() {
	// connect mongo
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error
	client, err = mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Fatal(err)
	}

	coll = client.Database("game").Collection("config")

	http.HandleFunc("/config", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getConfigHandler(w, r)
		case http.MethodPut:
			updateConfigHandler(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	log.Println("config-service running on :8001")
	log.Fatal(http.ListenAndServe(":8001", nil))
}
