package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	_ "github.com/lib/pq"
)

type Peer struct {
	// Host и Port — адрес пира; NodeID подтягивается после успешного опроса
	ID           int        `json:"id"`
	Host         string     `json:"host"`
	Port         int        `json:"port"`
	NodeID       string     `json:"node_id,omitempty"`
	Active       bool       `json:"active"`
	Manual       bool       `json:"manual"`
	LastChecked  *time.Time `json:"last_checked,omitempty"`
	DiscoveredAt time.Time  `json:"discovered_at"`
	Failures     int        `json:"failures"`
	LastError    string     `json:"last_error,omitempty"`
	Lat          *float64   `json:"lat,omitempty"`
	Lng          *float64   `json:"lng,omitempty"`
}

// PeerStore — хранилище пиров, работающее поверх PostgreSQL
type PeerStore struct {
	db     *sql.DB
	client *http.Client
}

func NewPeerStore(db *sql.DB) *PeerStore {
	return &PeerStore{
		db:     db,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

// geocodeIP пытается получить координаты для IP-адреса
func (s *PeerStore) geocodeIP(ip string) (lat, lng *float64) {
	// Попытка ipapi.co
	if lat, lng := s.tryIPAPI(ip); lat != nil && lng != nil {
		return lat, lng
	}
	// Фоллбэк на ipwho.is
	if lat, lng := s.tryIPWho(ip); lat != nil && lng != nil {
		return lat, lng
	}
	return nil, nil
}

// tryIPAPI запрашивает координаты через ipapi.co
func (s *PeerStore) tryIPAPI(ip string) (lat, lng *float64) {
	url := fmt.Sprintf("https://ipapi.co/%s/json/", ip)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, nil
	}

	var data struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, nil
	}

	if data.Latitude != 0 || data.Longitude != 0 {
		return &data.Latitude, &data.Longitude
	}

	return nil, nil
}

// tryIPWho запрашивает координаты через ipwho.is
func (s *PeerStore) tryIPWho(ip string) (lat, lng *float64) {
	url := fmt.Sprintf("https://ipwho.is/%s", ip)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, nil
	}

	var data struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, nil
	}

	if data.Latitude != 0 || data.Longitude != 0 {
		return &data.Latitude, &data.Longitude
	}

	return nil, nil
}

// Add добавляет пир (или обновляет существующий) и возвращает признак новой записи
func (s *PeerStore) Add(host string, port int, manual bool) (*Peer, bool, error) {
	host = sanitizeHost(host)
	if host == "" {
		return nil, false, errors.New("host is empty")
	}

	if port <= 0 || port > 65535 {
		return nil, false, fmt.Errorf("invalid port: %d", port)
	}

	if isLocalAddress(host) {
		return nil, false, nil
	}

	query := `
		INSERT INTO peers (host, port, manual_added)
		VALUES ($1, $2, $3)
		ON CONFLICT (host, port) DO UPDATE
		SET manual_added = peers.manual_added OR EXCLUDED.manual_added
		RETURNING 
			id,
			host,
			port,
			node_id,
			active,
			manual_added,
			last_checked,
			discovered_at,
			failures,
			last_error,
			(xmax = 0) AS inserted
	`

	var (
		peer        Peer
		nodeID      sql.NullString
		lastChecked sql.NullTime
		lastError   sql.NullString
		inserted    bool
	)

	err := s.db.QueryRow(query, host, port, manual).Scan(
		&peer.ID,
		&peer.Host,
		&peer.Port,
		&nodeID,
		&peer.Active,
		&peer.Manual,
		&lastChecked,
		&peer.DiscoveredAt,
		&peer.Failures,
		&lastError,
		&inserted,
	)
	if err != nil {
		return nil, false, err
	}

	if nodeID.Valid {
		peer.NodeID = nodeID.String
	}
	if lastChecked.Valid {
		t := lastChecked.Time
		peer.LastChecked = &t
	}
	if lastError.Valid {
		peer.LastError = lastError.String
	}

	// Геокодирование для нового пира
	if inserted {
		go s.geocodeAndUpdatePeer(host, port)
	}

	return &peer, inserted, nil
}

// AddWithNode добавляет пир (или обновляет существующий) и сразу сохраняет node_id/active
func (s *PeerStore) AddWithNode(host string, port int, manual bool, nodeID string, active bool) (*Peer, bool, error) {
	host = sanitizeHost(host)
	if host == "" {
		return nil, false, errors.New("host is empty")
	}

	if port <= 0 || port > 65535 {
		return nil, false, fmt.Errorf("invalid port: %d", port)
	}

	if isLocalAddress(host) {
		return nil, false, nil
	}

	query := `
		INSERT INTO peers (host, port, manual_added, node_id, active)
		VALUES ($1, $2, $3, NULLIF($4, ''), $5)
		ON CONFLICT (host, port) DO UPDATE
		SET manual_added = peers.manual_added OR EXCLUDED.manual_added,
		    node_id = COALESCE(NULLIF(EXCLUDED.node_id, ''), peers.node_id),
		    active = peers.active OR EXCLUDED.active
		RETURNING 
			id,
			host,
			port,
			node_id,
			active,
			manual_added,
			last_checked,
			discovered_at,
			failures,
			last_error,
			(xmax = 0) AS inserted
	`

	var (
		peer        Peer
		nodeIDNull  sql.NullString
		lastChecked sql.NullTime
		lastError   sql.NullString
		inserted    bool
	)

	err := s.db.QueryRow(query, host, port, manual, nodeID, active).Scan(
		&peer.ID,
		&peer.Host,
		&peer.Port,
		&nodeIDNull,
		&peer.Active,
		&peer.Manual,
		&lastChecked,
		&peer.DiscoveredAt,
		&peer.Failures,
		&lastError,
		&inserted,
	)
	if err != nil {
		return nil, false, err
	}

	if nodeIDNull.Valid {
		peer.NodeID = nodeIDNull.String
	}
	if lastChecked.Valid {
		t := lastChecked.Time
		peer.LastChecked = &t
	}
	if lastError.Valid {
		peer.LastError = lastError.String
	}

	// Геокодирование для нового пира
	if inserted {
		go s.geocodeAndUpdatePeer(host, port)
	}

	return &peer, inserted, nil
}

// geocodeAndUpdatePeer геокодирует IP и обновляет координаты в БД
func (s *PeerStore) geocodeAndUpdatePeer(host string, port int) {
	lat, lng := s.geocodeIP(host)
	if lat != nil && lng != nil {
		_, err := s.db.Exec(`
			UPDATE peers
			SET lat = $1, lng = $2
			WHERE host = $3 AND port = $4
		`, lat, lng, host, port)
		if err != nil {
			log.Printf("store: geocode update %s:%d error: %v\n", host, port, err)
		} else {
			log.Printf("store: geocoded %s:%d -> lat: %.4f, lng: %.4f\n", host, port, *lat, *lng)
		}
	}
}

// GeocodeEmptyCoordinates геокодирует пиры без координат
func (s *PeerStore) GeocodeEmptyCoordinates() {
	rows, err := s.db.Query(`
		SELECT host, port
		FROM peers
		WHERE lat IS NULL OR lng IS NULL
		LIMIT 10
	`)
	if err != nil {
		log.Printf("store: query empty coordinates error: %v\n", err)
		return
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var host string
		var port int
		if err := rows.Scan(&host, &port); err != nil {
			log.Printf("store: scan empty coordinates error: %v\n", err)
			continue
		}
		count++
		go s.geocodeAndUpdatePeer(host, port)
	}

	if count > 0 {
		log.Printf("store: запущено геокодирование для %d пиров без координат\n", count)
	}
}

// Delete удаляет пир и возвращает флаг, что запись существовала
func (s *PeerStore) Delete(host string, port int) bool {
	host = sanitizeHost(host)
	if host == "" {
		return false
	}

	res, err := s.db.Exec(`DELETE FROM peers WHERE host = $1 AND port = $2`, host, port)
	if err != nil {
		log.Printf("store: delete %s:%d error: %v\n", host, port, err)
		return false
	}

	rows, err := res.RowsAffected()
	if err != nil {
		log.Printf("store: delete %s:%d rows affected error: %v\n", host, port, err)
		return false
	}

	return rows > 0
}

// List загружает все текущие пиры из базы
func (s *PeerStore) List() []Peer {
	rows, err := s.db.Query(`
		SELECT 
			id,
			host,
			port,
			node_id,
			active,
			manual_added,
			last_checked,
			discovered_at,
			failures,
			last_error,
			lat,
			lng
		FROM peers
		ORDER BY host, port`)
	if err != nil {
		log.Printf("store: list peers error: %v\n", err)
		return nil
	}
	defer rows.Close()

	result := make([]Peer, 0)
	for rows.Next() {
		var (
			p           Peer
			nodeID      sql.NullString
			lastChecked sql.NullTime
			lastError   sql.NullString
			lat         sql.NullFloat64
			lng         sql.NullFloat64
		)

		if err := rows.Scan(
			&p.ID,
			&p.Host,
			&p.Port,
			&nodeID,
			&p.Active,
			&p.Manual,
			&lastChecked,
			&p.DiscoveredAt,
			&p.Failures,
			&lastError,
			&lat,
			&lng,
		); err != nil {
			log.Printf("store: scan peer error: %v\n", err)
			continue
		}

		if nodeID.Valid {
			p.NodeID = nodeID.String
		}
		if lastChecked.Valid {
			t := lastChecked.Time
			p.LastChecked = &t
		}
		if lastError.Valid {
			p.LastError = lastError.String
		}
		if lat.Valid {
			p.Lat = &lat.Float64
		}
		if lng.Valid {
			p.Lng = &lng.Float64
		}

		result = append(result, p)
	}

	return result
}

// MarkSuccess помечает пир как успешно опрошенный
func (s *PeerStore) MarkSuccess(host string, port int, nodeID string) {
	host = sanitizeHost(host)
	if host == "" {
		return
	}

	_, err := s.db.Exec(`
		UPDATE peers
		SET active = true,
		    failures = 0,
		    node_id = $1,
		    last_error = NULL,
		    last_checked = NOW()
		WHERE host = $2 AND port = $3
	`, nodeID, host, port)
	if err != nil {
		log.Printf("store: mark success %s:%d error: %v\n", host, port, err)
	}
}

// MarkFailure отмечает неудачный опрос и сохраняет текст ошибки
func (s *PeerStore) MarkFailure(host string, port int, failure error) {
	host = sanitizeHost(host)
	if host == "" {
		return
	}

	var errMsg sql.NullString
	if failure != nil {
		errMsg = sql.NullString{
			String: failure.Error(),
			Valid:  true,
		}
	}

	_, err := s.db.Exec(`
		UPDATE peers
		SET active = false,
		    failures = failures + 1,
		    last_error = $1,
		    last_checked = NOW()
		WHERE host = $2 AND port = $3
	`, errMsg, host, port)
	if err != nil {
		log.Printf("store: mark failure %s:%d error: %v\n", host, port, err)
	}
}

// nodeInfoResponse описывает ответ ноды на запрос /wallet/getnodeinfo
type nodeInfoResponse struct {
	PeerList []struct {
		Host   string `json:"host"`
		Port   int    `json:"port"`
		NodeID string `json:"nodeId"`
		Active bool   `json:"active"`
	} `json:"peerList"`
}

// Crawler периодически опрашивает известные пиры и ищет новых
type Crawler struct {
	store     *PeerStore
	client    *http.Client
	interval  time.Duration
	stopOnce  sync.Once
	stopCh    chan struct{}
	doneCh    chan struct{}
	triggerCh chan struct{}
}

// NewCrawler создаёт краулер с заданным интервалом опроса
func NewCrawler(store *PeerStore, interval time.Duration) *Crawler {
	return &Crawler{
		store:     store,
		client:    &http.Client{Timeout: 10 * time.Second},
		interval:  interval,
		stopCh:    make(chan struct{}),
		doneCh:    make(chan struct{}),
		triggerCh: make(chan struct{}, 1),
	}
}

// Start запускает цикл опроса в отдельной горутине
func (c *Crawler) Start() {
	go c.run()
}

func (c *Crawler) run() {
	defer close(c.doneCh)

	c.scan()

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.scan()
		case <-c.triggerCh:
			c.scan()
		case <-c.stopCh:
			return
		}
	}
}

// Stop корректно завершает работу краулера и ждёт остановки
func (c *Crawler) Stop() {
	c.stopOnce.Do(func() {
		close(c.stopCh)
	})
	<-c.doneCh
}

// Trigger инициирует внеочередной опрос всех пиров
func (c *Crawler) Trigger() {
	select {
	case c.triggerCh <- struct{}{}:
	default:
	}
}

// scan последовательо опрашивает все известные пиры
func (c *Crawler) scan() {
	peers := c.store.List()
	if len(peers) == 0 {
		log.Println("crawler: нет пиров для опроса")
		return
	}

	log.Printf("crawler: опрос %d пиров\n", len(peers))
	for _, peer := range peers {
		c.crawlPeer(peer.Host, peer.Port)
	}

	// Геокодирование пиров с пустыми координатами
	c.store.GeocodeEmptyCoordinates()
}

// crawlPeer выполняет HTTP-запрос к конкретной ноде и обрабатывает список соседей
func (c *Crawler) crawlPeer(host string, port int) {
	url := fmt.Sprintf("http://%s:%d/wallet/getnodeinfo", host, port)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		c.store.MarkFailure(host, port, err)
		return
	}
	req.Header.Set("User-Agent", "orgon-map-simple/1.0")

	resp, err := c.client.Do(req)
	if err != nil {
		c.store.MarkFailure(host, port, err)
		log.Printf("crawler: %s:%d недоступен: %v\n", host, port, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.store.MarkFailure(host, port, fmt.Errorf("unexpected status: %d", resp.StatusCode))
		log.Printf("crawler: %s:%d ответил статусом %d\n", host, port, resp.StatusCode)
		return
	}

	var payload nodeInfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		c.store.MarkFailure(host, port, err)
		log.Printf("crawler: %s:%d неверный JSON: %v\n", host, port, err)
		return
	}

	nodeID := ""
	if len(payload.PeerList) > 0 {
		nodeID = payload.PeerList[0].NodeID
	}
	c.store.MarkSuccess(host, port, nodeID)
	log.Printf("crawler: %s:%d активен, найдено %d соседей\n", host, port, len(payload.PeerList))

	for _, candidate := range payload.PeerList {
		discoveredHost := sanitizeHost(candidate.Host)
		if discoveredHost == "" || candidate.Port <= 0 || candidate.Port > 65535 {
			continue
		}

		if _, added, err := c.store.AddWithNode(discoveredHost, candidate.Port, false, candidate.NodeID, candidate.Active); err == nil && added {
			log.Printf("crawler: найден новый пир %s:%d (через %s:%d)\n", discoveredHost, candidate.Port, host, port)
		}
	}
}

// apiServer инкапсулирует обработчики HTTP API
type apiServer struct {
	store   *PeerStore
	crawler *Crawler
}

// router настраивает таблицу маршрутов
func (a *apiServer) router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", a.handleHealth)
	mux.HandleFunc("/get", a.handleGet)
	mux.HandleFunc("/add", a.handleAdd)
	mux.HandleFunc("/add/", a.handleAdd)
	mux.HandleFunc("/delete", a.handleDelete)
	mux.HandleFunc("/delete/", a.handleDelete)
	if a.crawler != nil {
		mux.HandleFunc("/crawl", a.handleCrawl)
	}
	return mux
}

func (a *apiServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *apiServer) handleCrawl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	a.crawler.Trigger()
	writeJSON(w, http.StatusAccepted, map[string]string{
		"status": "scheduled",
	})
}

func (a *apiServer) handleGet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	peers := a.store.List()
	if peers == nil {
		peers = []Peer{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"count": len(peers),
		"peers": peers,
	})
}

func (a *apiServer) handleAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/add")
	path = strings.TrimPrefix(path, "/")
	if path == "" {
		http.Error(w, "укажите host:port или JSON-массив пиров", http.StatusBadRequest)
		return
	}

	decoded, err := url.PathUnescape(path)
	if err != nil {
		http.Error(w, "не удалось декодировать путь", http.StatusBadRequest)
		return
	}
	decoded = strings.TrimSpace(decoded)

	type peerInput struct {
		Host   string `json:"host"`
		Port   int    `json:"port"`
		Manual *bool  `json:"manual"`
	}

	added := 0
	existing := 0
	skipped := 0
	var errorsList []string

	addPeer := func(host string, port int, manual bool) {
		if host == "" || port == 0 {
			skipped++
			return
		}

		peer, created, err := a.store.Add(host, port, manual)
		if err != nil {
			errorsList = append(errorsList, fmt.Sprintf("%s:%d - %v", host, port, err))
			return
		}

		if peer == nil {
			skipped++
			return
		}

		if created {
			added++
		} else {
			existing++
		}
	}

	if strings.HasPrefix(decoded, "[") {
		var payload []peerInput
		if err := json.Unmarshal([]byte(decoded), &payload); err != nil {
			http.Error(w, "некорректный JSON массив", http.StatusBadRequest)
			return
		}
		if len(payload) == 0 {
			http.Error(w, "список пиров пуст", http.StatusBadRequest)
			return
		}
		for _, item := range payload {
			manual := true
			if item.Manual != nil {
				manual = *item.Manual
			}
			addPeer(item.Host, item.Port, manual)
		}
	} else {
		host, port, err := parseHostPort(decoded)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		addPeer(host, port, true)
	}

	status := http.StatusOK
	if added == 0 && len(errorsList) > 0 {
		status = http.StatusBadRequest
	}

	writeJSON(w, status, map[string]any{
		"added":    added,
		"existing": existing,
		"skipped":  skipped,
		"errors":   errorsList,
	})
}

func (a *apiServer) handleDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/delete")
	path = strings.TrimPrefix(path, "/")
	if path == "" {
		http.Error(w, "укажите host:port", http.StatusBadRequest)
		return
	}

	decoded, err := url.PathUnescape(path)
	if err != nil {
		http.Error(w, "не удалось декодировать путь", http.StatusBadRequest)
		return
	}
	decoded = strings.TrimSpace(decoded)

	host, port, err := parseHostPort(decoded)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if deleted := a.store.Delete(host, port); !deleted {
		http.Error(w, "peer not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status": "deleted",
	})
}

// sanitizeHost приводит хост к нормализованному виду
func sanitizeHost(host string) string {
	host = strings.TrimSpace(host)
	host = strings.TrimPrefix(host, "/")
	host = strings.Trim(host, "[]")
	if host == "" {
		return host
	}

	if ip := net.ParseIP(host); ip != nil {
		return ip.String()
	}

	return strings.ToLower(host)
}

// isLocalAddress определяет, является ли адрес локальным/частным
func isLocalAddress(host string) bool {
	host = strings.ToLower(host)
	if host == "localhost" || strings.HasPrefix(host, "127.") {
		return true
	}

	if strings.HasPrefix(host, "10.") {
		return true
	}

	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback()
	}

	return false
}

// parseHostPort разбирает строку формата host:port
func parseHostPort(input string) (string, int, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", 0, errors.New("empty host:port string")
	}

	host, portStr, found := strings.Cut(input, ":")
	if !found {
		return "", 0, fmt.Errorf("expected host:port, got %q", input)
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return "", 0, fmt.Errorf("invalid port %q: %w", portStr, err)
	}

	return sanitizeHost(host), port, nil
}

type seedEntry struct {
	Host string
	Port int
}

// parseSeeds разбивает CSV-строку сидов и фильтрует ошибки
func parseSeeds(seeds string) []seedEntry {
	entries := strings.Split(seeds, ",")
	result := make([]seedEntry, 0, len(entries))
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		host, port, err := parseHostPort(entry)
		if err != nil {
			log.Printf("seed %q skipped: %v\n", entry, err)
			continue
		}
		result = append(result, seedEntry{Host: host, Port: port})
	}
	return result
}

// writeJSON сериализует структуру в JSON и отправляет клиенту
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("api: failed to encode response: %v\n", err)
	}
}

type dbConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// initDB устанавливает подключение к PostgreSQL и проверяет его
func initDB(cfg dbConfig) (*sql.DB, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.Password,
		cfg.Name,
		cfg.SSLMode,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	db.SetMaxIdleConns(5)
	db.SetMaxOpenConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

// createTables создаёт таблицы, необходимые сервису
func createTables(db *sql.DB) error {
	const query = `
CREATE TABLE IF NOT EXISTS peers (
	id SERIAL PRIMARY KEY,
	host TEXT NOT NULL,
	port INTEGER NOT NULL,
	node_id TEXT,
	active BOOLEAN DEFAULT false,
	manual_added BOOLEAN DEFAULT false,
	last_checked TIMESTAMP WITH TIME ZONE,
	discovered_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
	failures INTEGER DEFAULT 0,
	last_error TEXT,
	lat DOUBLE PRECISION,
	lng DOUBLE PRECISION,
	UNIQUE(host, port)
);

CREATE INDEX IF NOT EXISTS idx_peers_host_port ON peers(host, port);
CREATE INDEX IF NOT EXISTS idx_peers_last_checked ON peers(last_checked);
CREATE INDEX IF NOT EXISTS idx_peers_coordinates ON peers(lat, lng);
`

	_, err := db.Exec(query)
	return err
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func main() {
	// Опция включения краулера: CLI-флаг -crawler и/или переменная окружения ENABLE_CRAWLER
	crawlerDefault := false
	if v := os.Getenv("ENABLE_CRAWLER"); v != "" {
		l := strings.ToLower(v)
		crawlerDefault = l == "1" || l == "true" || l == "yes" || l == "on"
	}
	enableCrawler := flag.Bool("crawler", crawlerDefault, "start background crawler")
	flag.Parse()

	interval := 30 * time.Minute
	if envInterval := os.Getenv("CRAWL_INTERVAL"); envInterval != "" {
		if parsed, err := time.ParseDuration(envInterval); err == nil {
			interval = parsed
		} else {
			log.Printf("warn: invalid CRAWL_INTERVAL %q: %v\n", envInterval, err)
		}
	}

	listenAddr := getEnv("LISTEN_ADDR", ":8080")
	seeds := getEnv("SEED_NODES", "")

	db, err := initDB(dbConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "5432"),
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "alibi300403"),
		Name:     getEnv("DB_NAME", "orgon_map"),
		SSLMode:  getEnv("DB_SSLMODE", "disable"),
	})
	if err != nil {
		log.Fatalf("db: подключение не удалось: %v", err)
	}
	defer db.Close()

	if err := createTables(db); err != nil {
		log.Fatalf("db: ошибка создания таблиц: %v", err)
	}
	log.Println("db: подключение установлено, таблицы готовы")

	store := NewPeerStore(db)

	if seeds != "" {
		for _, entry := range parseSeeds(seeds) {
			if _, created, err := store.Add(entry.Host, entry.Port, true); err != nil {
				log.Printf("seed %s:%d skipped: %v\n", entry.Host, entry.Port, err)
				continue
			} else if created {
				log.Printf("seed добавлен: %s:%d\n", entry.Host, entry.Port)
			}
		}
	}

	var api *apiServer
	if *enableCrawler {
		crawler := NewCrawler(store, interval)
		crawler.Start()
		defer crawler.Stop()
		log.Println("crawler: включен")
		api = &apiServer{
			store:   store,
			crawler: crawler,
		}
	} else {
		log.Println("crawler: выключен (API-only режим)")
		api = &apiServer{
			store:   store,
			crawler: nil,
		}
	}

	server := &http.Server{
		Addr:    listenAddr,
		Handler: api.router(),
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("api: сервер слушает %s\n", listenAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("api: сервер завершился с ошибкой: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("завершение работы, ожидаем остановки...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("api: graceful shutdown error: %v", err)
	} else {
		log.Println("api: сервер остановлен")
	}
}
