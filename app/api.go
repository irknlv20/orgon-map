package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type API struct {
	db *sql.DB
}

func NewAPI(db *sql.DB) *API {
	return &API{db: db}
}

func (a *API) Router() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/peers", a.handlePeers)
	mux.HandleFunc("/api/v1/peer", a.handleSinglePeer)   // новый роут для одного пира
	mux.HandleFunc("/api/v1/peers/", a.handlePeerDelete) // для DELETE с параметрами
	mux.HandleFunc("/health", a.handleHealth)

	return mux
}

// Обработка GET и POST /api/peers (множественные)
func (a *API) handlePeers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.getPeers(w, r)
	case http.MethodPost:
		a.addMultiplePeers(w, r)
	default:
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
	}
}

// Новый роут для добавления одного пира
// POST /api/peer
func (a *API) handleSinglePeer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var req AddPeerRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный формат данных", http.StatusBadRequest)
		return
	}

	if req.Host == "" || req.Port == 0 {
		http.Error(w, "Укажите host и port", http.StatusBadRequest)
		return
	}

	// Добавляем с флагом manual_added = true
	if err := AddPeer(a.db, req.Host, req.Port, true); err != nil {
		log.Printf("Ошибка добавления пира %s:%d: %v", req.Host, req.Port, err)
		http.Error(w, "Ошибка добавления пира", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Пир добавлен",
		"peer": map[string]interface{}{
			"host": req.Host,
			"port": req.Port,
		},
	})

	log.Printf("✓ Добавлен пир вручную: %s:%d", req.Host, req.Port)
}

// GET /api/peers - получить все пиры
func (a *API) getPeers(w http.ResponseWriter, r *http.Request) {
	peers, err := GetAllPeers(a.db)
	if err != nil {
		log.Printf("Ошибка получения пиров: %v", err)
		http.Error(w, "Ошибка получения данных", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"count":   len(peers),
		"peers":   peers,
	})
}

// POST /api/peers - добавить несколько пиров
func (a *API) addMultiplePeers(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Peers []AddPeerRequest `json:"peers"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный формат данных", http.StatusBadRequest)
		return
	}

	if len(req.Peers) == 0 {
		http.Error(w, "Не указаны пиры для добавления", http.StatusBadRequest)
		return
	}

	added := 0
	for _, p := range req.Peers {
		if p.Host == "" || p.Port == 0 {
			continue
		}

		// Добавляем с флагом manual_added = true
		if err := AddPeer(a.db, p.Host, p.Port, true); err != nil {
			log.Printf("Ошибка добавления пира %s:%d: %v", p.Host, p.Port, err)
			continue
		}
		added++
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"added":   added,
		"message": "Пиры добавлены",
	})

	log.Printf("✓ Добавлено %d пир(ов) вручную", added)
}

// DELETE /api/peers/{host}/{port} - удалить пир
func (a *API) handlePeerDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	// Парсим путь /api/peers/{host}/{port}
	path := strings.TrimPrefix(r.URL.Path, "/api/peers/")
	parts := strings.Split(path, "/")

	if len(parts) < 2 {
		http.Error(w, "Укажите host и port", http.StatusBadRequest)
		return
	}

	host := parts[0]
	port, err := strconv.Atoi(parts[1])
	if err != nil {
		http.Error(w, "Неверный порт", http.StatusBadRequest)
		return
	}

	if err := DeletePeer(a.db, host, port); err != nil {
		log.Printf("Ошибка удаления пира %s:%d: %v", host, port, err)
		http.Error(w, "Ошибка удаления", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Пир удален",
	})

	log.Printf("✓ Удален пир %s:%d", host, port)
}

// Health check
func (a *API) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "ok",
	})
}
