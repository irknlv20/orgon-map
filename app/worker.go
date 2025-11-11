package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

type Worker struct {
	db       *sql.DB
	interval time.Duration
	stopCh   chan struct{}
}

func NewWorker(db *sql.DB, interval time.Duration) *Worker {
	return &Worker{
		db:       db,
		interval: interval,
		stopCh:   make(chan struct{}),
	}
}

func (w *Worker) Start() {
	log.Println("✓ Воркер запущен, интервал опроса:", w.interval)

	// Сразу делаем первую проверку
	w.checkPeers()

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.checkPeers()
		case <-w.stopCh:
			log.Println("Воркер остановлен")
			return
		}
	}
}

func (w *Worker) Stop() {
	close(w.stopCh)
}

// Проверка всех пиров в БД
func (w *Worker) checkPeers() {
	peers, err := GetAllPeers(w.db)
	if err != nil {
		log.Printf("Ошибка получения пиров: %v", err)
		return
	}

	if len(peers) == 0 {
		log.Println("Нет пиров в базе для проверки")
		return
	}

	log.Printf("→ Начинаем опрос %d пир(ов)", len(peers))

	newPeersCount := 0
	for _, peer := range peers {
		// Получаем информацию о ноде
		nodeInfo, err := w.fetchNodeInfo(peer.Host, peer.Port)
		if err != nil {
			log.Printf("✗ Ошибка опроса %s:%d - %v", peer.Host, peer.Port, err)
			UpdatePeerInfo(w.db, peer.Host, peer.Port, peer.NodeID, false)
			continue
		}

		// Обновляем информацию о текущем пире
		if len(nodeInfo.PeerList) > 0 {
			// Берем первый пир для получения общего nodeId (они все одинаковые)
			UpdatePeerInfo(w.db, peer.Host, peer.Port, nodeInfo.PeerList[0].NodeID, true)
		}

		log.Printf("✓ %s:%d - найдено %d пир(ов)", peer.Host, peer.Port, len(nodeInfo.PeerList))

		// Обрабатываем найденные пиры
		for _, peerInfo := range nodeInfo.PeerList {
			host := strings.TrimPrefix(peerInfo.Host, "/")

			// Проверяем существует ли уже
			exists, err := PeerExists(w.db, host, peerInfo.Port)
			if err != nil {
				log.Printf("Ошибка проверки пира: %v", err)
				continue
			}

			if !exists {
				// Новый пир, добавляем
				if err := AddPeer(w.db, host, peerInfo.Port, false); err != nil {
					log.Printf("Ошибка добавления нового пира %s:%d: %v", host, peerInfo.Port, err)
					continue
				}
				log.Printf("  + Новый пир: %s:%d", host, peerInfo.Port)
				newPeersCount++

				// Сразу пробуем опросить новый пир
				go w.checkNewPeer(host, peerInfo.Port)
			}
		}

		// Небольшая пауза между запросами
		time.Sleep(2 * time.Second)
	}

	log.Printf("✓ Опрос завершен. Добавлено новых пиров: %d", newPeersCount)
}

// Проверка нового пира
func (w *Worker) checkNewPeer(host string, port int) {
	log.Printf("→ Проверяем новый пир %s:%d", host, port)

	nodeInfo, err := w.fetchNodeInfo(host, port)
	if err != nil {
		log.Printf("✗ Новый пир %s:%d недоступен: %v", host, port, err)
		UpdatePeerInfo(w.db, host, port, "", false)
		return
	}

	// Обновляем информацию
	if len(nodeInfo.PeerList) > 0 {
		UpdatePeerInfo(w.db, host, port, nodeInfo.PeerList[0].NodeID, true)
		log.Printf("✓ Новый пир %s:%d активен, найдено %d пир(ов)", host, port, len(nodeInfo.PeerList))

		// Добавляем его пиры тоже
		for _, peerInfo := range nodeInfo.PeerList {
			peerHost := strings.TrimPrefix(peerInfo.Host, "/")
			exists, _ := PeerExists(w.db, peerHost, peerInfo.Port)
			if !exists {
				AddPeer(w.db, peerHost, peerInfo.Port, false)
				log.Printf("  + Найден пир через новую ноду: %s:%d", peerHost, peerInfo.Port)
			}
		}
	}
}

// Запрос к ноде для получения информации
func (w *Worker) fetchNodeInfo(host string, port int) (*NodeInfoResponse, error) {
	url := fmt.Sprintf("http://%s:%d/wallet/getnodeinfo", host, port)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("статус ответа: %d", resp.StatusCode)
	}

	var nodeInfo NodeInfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&nodeInfo); err != nil {
		return nil, err
	}

	return &nodeInfo, nil
}

