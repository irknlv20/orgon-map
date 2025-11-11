package main

import "time"

// Пир - нода в сети
type Peer struct {
	ID           int       `json:"id"`
	Host         string    `json:"host"`          // IP адрес
	Port         int       `json:"port"`          // Порт
	NodeID       string    `json:"node_id"`       // Уникальный ID ноды
	Active       bool      `json:"active"`        // Активна ли нода
	ManualAdded  bool      `json:"manual_added"`  // Добавлена вручную
	LastChecked  *time.Time `json:"last_checked"` // Последняя проверка
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Данные для добавления пира
type AddPeerRequest struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

// Ответ от ноды
type NodeInfoResponse struct {
	PeerList []PeerInfo `json:"peerList"`
}

// Информация о пире из API ноды
type PeerInfo struct {
	Host   string `json:"host"`   // формат: "/127.0.0.1"
	Port   int    `json:"port"`
	NodeID string `json:"nodeId"`
	Active bool   `json:"active"`
}

