package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

const dashboardHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Location Sharing Dashboard</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
            color: #333;
        }

        .container {
            max-width: 1200px;
            margin: 0 auto;
        }

        .header {
            background: white;
            padding: 30px;
            border-radius: 10px;
            box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
            margin-bottom: 20px;
            text-align: center;
        }

        .header h1 {
            color: #667eea;
            margin-bottom: 10px;
        }

        .header p {
            color: #666;
            font-size: 14px;
        }

        .stats {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 15px;
            margin-top: 20px;
        }

        .stat-card {
            background: #f8f9fa;
            padding: 15px;
            border-radius: 8px;
            text-align: center;
            border-left: 4px solid #667eea;
        }

        .stat-value {
            font-size: 28px;
            font-weight: bold;
            color: #667eea;
        }

        .stat-label {
            font-size: 12px;
            color: #999;
            margin-top: 5px;
            text-transform: uppercase;
        }

        .main-grid {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 20px;
            margin-bottom: 20px;
        }

        @media (max-width: 768px) {
            .main-grid {
                grid-template-columns: 1fr;
            }
        }

        .card {
            background: white;
            padding: 25px;
            border-radius: 10px;
            box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
        }

        .card h2 {
            color: #667eea;
            margin-bottom: 15px;
            font-size: 18px;
            border-bottom: 2px solid #f0f0f0;
            padding-bottom: 10px;
        }

        .client-list {
            list-style: none;
            max-height: 400px;
            overflow-y: auto;
        }

        .client-item {
            padding: 12px;
            margin-bottom: 8px;
            background: #f8f9fa;
            border-radius: 6px;
            border-left: 4px solid #667eea;
            display: flex;
            justify-content: space-between;
            align-items: center;
            animation: slideIn 0.3s ease;
        }

        @keyframes slideIn {
            from {
                opacity: 0;
                transform: translateX(-10px);
            }
            to {
                opacity: 1;
                transform: translateX(0);
            }
        }

        .client-item.new {
            background: #e3f2fd;
            border-left-color: #4caf50;
        }

        .client-info {
            flex: 1;
        }

        .client-id {
            font-family: monospace;
            font-size: 12px;
            color: #999;
            margin-top: 4px;
        }

        .client-coords {
            font-size: 12px;
            color: #667eea;
            margin-top: 4px;
            font-family: monospace;
        }

        .status-indicator {
            display: inline-block;
            width: 8px;
            height: 8px;
            border-radius: 50%;
            background: #4caf50;
            animation: pulse 2s infinite;
            margin-left: 8px;
        }

        @keyframes pulse {
            0%, 100% {
                opacity: 1;
            }
            50% {
                opacity: 0.5;
            }
        }

        .test-section {
            background: white;
            padding: 25px;
            border-radius: 10px;
            box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
        }


        .test-section h2 {
            color: #667eea;
            margin-bottom: 15px;
            font-size: 18px;
        }

        .form-group {
            margin-bottom: 15px;
        }

        .form-group label {
            display: block;
            margin-bottom: 5px;
            font-weight: 500;
            color: #555;
            font-size: 14px;
        }

        .form-group input {
            width: 100%;
            padding: 10px;
            border: 1px solid #ddd;
            border-radius: 5px;
            font-family: monospace;
            font-size: 14px;
        }

        .form-group input:focus {
            outline: none;
            border-color: #667eea;
            box-shadow: 0 0 5px rgba(102, 126, 234, 0.3);
        }

        .button-group {
            display: flex;
            gap: 10px;
            flex-wrap: wrap;
        }

        button {
            padding: 10px 15px;
            border: none;
            border-radius: 5px;
            font-weight: 500;
            cursor: pointer;
            font-size: 14px;
            transition: all 0.3s ease;
        }

        .btn-primary {
            background: #667eea;
            color: white;
        }

        .btn-primary:hover {
            background: #5568d3;
            transform: translateY(-2px);
            box-shadow: 0 4px 8px rgba(102, 126, 234, 0.4);
        }

        .btn-secondary {
            background: #f0f0f0;
            color: #333;
        }

        .btn-secondary:hover {
            background: #e0e0e0;
        }

        .success-message {
            padding: 10px;
            background: #d4edda;
            color: #155724;
            border-radius: 5px;
            margin-top: 10px;
            display: none;
        }

        .error-message {
            padding: 10px;
            background: #f8d7da;
            color: #721c24;
            border-radius: 5px;
            margin-top: 10px;
            display: none;
        }

        .update-indicator {
            font-size: 12px;
            color: #999;
            margin-top: 10px;
        }

        .last-update {
            color: #667eea;
            font-weight: 500;
        }

        pre {
            background: #2d2d2d;
            color: #f8f8f2;
            padding: 15px;
            border-radius: 5px;
            overflow-x: auto;
            font-size: 12px;
            margin: 10px 0;
        }

        .empty-state {
            text-align: center;
            padding: 40px 20px;
            color: #999;
        }

        .empty-state svg {
            width: 60px;
            height: 60px;
            margin-bottom: 15px;
            opacity: 0.3;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Location Sharing Dashboard</h1>
            <p>Real-time GPS tracking with WebSocket updates and proximity filtering</p>
            <div class="stats">
                <div class="stat-card">
                    <div class="stat-value" id="stat-active">0</div>
                    <div class="stat-label">Active Clients</div>
                </div>
                <div class="stat-card">
                    <div class="stat-value" id="stat-radius">5</div>
                    <div class="stat-label">Default Radius (km)</div>
                </div>
                <div class="stat-card">
                    <div class="stat-value" id="stat-updates">0</div>
                    <div class="stat-label">Updates Received</div>
                </div>
                <div class="stat-card">
                    <div class="stat-value" id="stat-connection">●</div>
                    <div class="stat-label">Connection Status</div>
                </div>
            </div>
        </div>

        <div class="main-grid">
            <div class="card">
                <h2>Active Clients</h2>
                <ul class="client-list" id="client-list">
                    <div class="empty-state">
                        <p>Waiting for connections...</p>
                    </div>
                </ul>
                <div class="update-indicator">
                    Last update: <span class="last-update" id="last-update-time">Never</span>
                </div>
            </div>

            <div class="card">
                <h2>Nearby Search</h2>
                <div class="form-group">
                    <label>Latitude</label>
                    <input type="number" id="search-lat" placeholder="e.g., 40.7128" step="0.0001" min="-90" max="90">
                </div>
                <div class="form-group">
                    <label>Longitude</label>
                    <input type="number" id="search-lon" placeholder="e.g., -74.0060" step="0.0001" min="-180" max="180">
                </div>
                <div class="form-group">
                    <label>Radius (km)</label>
                    <input type="number" id="search-radius" placeholder="e.g., 5" step="0.1" min="0.1" value="5">
                </div>
                <div class="button-group">
                    <button class="btn-primary" onclick="performSearch()">Search Nearby</button>
                    <button class="btn-secondary" onclick="useCurrentLocation()">Use My Location</button>
                </div>
                <div class="success-message" id="search-result"></div>
                <div class="error-message" id="search-error"></div>
            </div>
        </div>

        <div class="test-section">
            <h2>Test Location Updates</h2>
            <p style="margin-bottom: 15px; color: #666; font-size: 14px;">
                Use this to simulate GPS location updates via REST API:
            </p>
            <div class="form-group">
                <label>Device ID</label>
                <input type="text" id="test-device-id" placeholder="e.g., device-001" value="test-device-001">
            </div>
            <div class="form-group">
                <label>User ID</label>
                <input type="text" id="test-user-id" placeholder="e.g., user-001" value="user-001">
            </div>
            <div class="form-group">
                <label>Latitude</label>
                <input type="number" id="test-lat" placeholder="40.7128" step="0.0001" min="-90" max="90" value="40.7128">
            </div>
            <div class="form-group">
                <label>Longitude</label>
                <input type="number" id="test-lon" placeholder="-74.0060" step="0.0001" min="-180" max="180" value="-74.0060">
            </div>
            <div class="form-group">
                <label>Search Radius (km, optional)</label>
                <input type="number" id="test-radius" placeholder="Leave empty for default" step="0.1" min="0.1">
            </div>
            <div class="button-group">
                <button class="btn-primary" onclick="sendTestUpdate()">Send Update</button>
                <button class="btn-secondary" onclick="clearTestForm()">Clear</button>
            </div>
            <div class="success-message" id="test-success"></div>
            <div class="error-message" id="test-error"></div>
            <pre id="test-request-preview"></pre>
        </div>
    </div>

    <script>
        const POLL_INTERVAL = 3000;
        let updateCount = 0;
        let clientsMap = new Map();

        async function fetchClients() {
            try {
                const response = await fetch('/api/clients');
                const data = await response.json();
                const list = document.getElementById('client-list');
                
                if (data.count === 0) {
                    list.innerHTML = '<div class="empty-state"><p>No connected clients</p></div>';
                } else {
                    list.innerHTML = '';
                    data.clients.forEach(client => {
                        const clientEl = createClientElement(client);
                        list.appendChild(clientEl);
                    });
                }

                document.getElementById('stat-active').textContent = data.count;
                document.getElementById('last-update-time').textContent = new Date().toLocaleTimeString();
            } catch (err) {
                console.error('Error fetching clients:', err);
            }
        }

        function createClientElement(client) {
            const li = document.createElement('li');
            li.className = 'client-item new';
            li.innerHTML = '<div class="client-info"><div><strong>' + client.user_id + '</strong> <span class="status-indicator"></span></div><div class="client-id">Device: ' + client.id + '</div><div class="client-coords">Lat: ' + client.latitude.toFixed(4) + ', Lon: ' + client.longitude.toFixed(4) + '</div>' + (client.distance !== undefined ? '<div class="client-coords">Distance: ' + client.distance.toFixed(2) + ' km</div>' : '') + '</div>';
            return li;
        }

        async function sendTestUpdate() {
            const deviceId = document.getElementById('test-device-id').value;
            const userId = document.getElementById('test-user-id').value;
            const lat = parseFloat(document.getElementById('test-lat').value);
            const lon = parseFloat(document.getElementById('test-lon').value);
            const radius = document.getElementById('test-radius').value;

            if (!deviceId || !userId || isNaN(lat) || isNaN(lon)) {
                showError('test-error', 'Please fill in all required fields');
                return;
            }

            const payload = {
                device_id: deviceId,
                user_id: userId,
                latitude: lat,
                longitude: lon
            };

            if (radius) {
                payload.radius = parseFloat(radius);
            }

            document.getElementById('test-request-preview').textContent = JSON.stringify(payload, null, 2);

            try {
                const response = await fetch('/update-location', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(payload)
                });

                if (response.ok) {
                    showSuccess('test-success', 'Location update sent successfully!');
                    document.getElementById('test-error').style.display = 'none';
                    updateCount++;
                    document.getElementById('stat-updates').textContent = updateCount;
                } else {
                    showError('test-error', 'Failed to send update: ' + response.statusText);
                }
            } catch (err) {
                showError('test-error', 'Error: ' + err.message);
            }
        }

        async function performSearch() {
            const lat = document.getElementById('search-lat').value;
            const lon = document.getElementById('search-lon').value;
            const radius = document.getElementById('search-radius').value;

            if (!lat || !lon || !radius) {
                showError('search-error', 'Please fill in all search fields');
                return;
            }

            try {
                const response = await fetch('/nearby?lat=' + lat + '&lon=' + lon + '&radius=' + radius);
                const data = await response.json();

                if (data.count === 0) {
                    showSuccess('search-result', 'No clients found within ' + radius + ' km');
                } else {
                    let html = '<strong>Found ' + data.count + ' client(s) within ' + radius + ' km:</strong><br>';
                    data.clients.forEach(client => {
                        html += '<div style="margin-top: 8px; padding: 8px; background: white; border-radius: 4px;"><strong>' + client.user_id + '</strong> (' + client.id + ')<br>Lat: ' + client.latitude.toFixed(4) + ', Lon: ' + client.longitude.toFixed(4) + '<br>Distance: ' + client.distance.toFixed(2) + ' km</div>';
                    });
                    document.getElementById('search-result').innerHTML = html;
                    document.getElementById('search-result').style.display = 'block';
                }
                document.getElementById('search-error').style.display = 'none';
            } catch (err) {
                showError('search-error', 'Error: ' + err.message);
            }
        }

        function useCurrentLocation() {
            if (!navigator.geolocation) {
                showError('search-error', 'Geolocation not supported');
                return;
            }

            navigator.geolocation.getCurrentPosition(
                (position) => {
                    document.getElementById('search-lat').value = position.coords.latitude.toFixed(4);
                    document.getElementById('search-lon').value = position.coords.longitude.toFixed(4);
                    showSuccess('search-result', 'Location loaded from browser GPS');
                },
                (error) => {
                    showError('search-error', 'Location access denied: ' + error.message);
                }
            );
        }

        function clearTestForm() {
            document.getElementById('test-device-id').value = 'test-device-001';
            document.getElementById('test-user-id').value = 'user-001';
            document.getElementById('test-lat').value = '40.7128';
            document.getElementById('test-lon').value = '-74.0060';
            document.getElementById('test-radius').value = '';
            document.getElementById('test-request-preview').textContent = '';
            hideMessages('test-success', 'test-error');
        }

        function showSuccess(elemId, message) {
            const elem = document.getElementById(elemId);
            elem.textContent = message;
            elem.style.display = 'block';
        }

        function showError(elemId, message) {
            const elem = document.getElementById(elemId);
            elem.textContent = message;
            elem.style.display = 'block';
        }

        function hideMessages() {
            for (let i = 0; i < arguments.length; i++) {
                document.getElementById(arguments[i]).style.display = 'none';
            }
        }

        fetchClients();
        setInterval(fetchClients, POLL_INTERVAL);
    </script>
</body>
</html>`

// RegisterRoutes sets up HTTP endpoints
func RegisterRoutes(hub *Hub) {
	// WebSocket endpoint
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		HandleWebSocket(hub, w, r)
	})

	// Update location via REST
	http.HandleFunc("/update-location", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req LocationUpdateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if req.DeviceID == "" || req.UserID == "" {
			http.Error(w, "Missing required fields: device_id, user_id", http.StatusBadRequest)
			return
		}

		if req.Latitude < -90 || req.Latitude > 90 || req.Longitude < -180 || req.Longitude > 180 {
			http.Error(w, "Invalid coordinates", http.StatusBadRequest)
			return
		}

		hub.UpdateLocation(req.DeviceID, req.UserID, req.Latitude, req.Longitude)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
	})

	// Get nearby clients
	http.HandleFunc("/nearby", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		latStr := r.URL.Query().Get("lat")
		lonStr := r.URL.Query().Get("lon")
		radiusStr := r.URL.Query().Get("radius")

		if latStr == "" || lonStr == "" {
			http.Error(w, "Missing required query parameters: lat, lon", http.StatusBadRequest)
			return
		}

		lat, err := strconv.ParseFloat(latStr, 64)
		if err != nil {
			http.Error(w, "Invalid latitude", http.StatusBadRequest)
			return
		}

		lon, err := strconv.ParseFloat(lonStr, 64)
		if err != nil {
			http.Error(w, "Invalid longitude", http.StatusBadRequest)
			return
		}

		radius := hub.DefaultRadius
		if radiusStr != "" {
			if r, err := strconv.ParseFloat(radiusStr, 64); err == nil && r > 0 {
				radius = r
			}
		}

		nearby := hub.GetNearbyClients(lat, lon, radius)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(ClientListResponse{
			Count:   len(nearby),
			Clients: nearby,
		})
	})

	// Get all connected clients
	http.HandleFunc("/api/clients", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		clients := hub.GetAllClients()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(ClientListResponse{
			Count:   len(clients),
			Clients: clients,
		})
	})

	// Health check
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
	})

	// Serve dashboard
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(dashboardHTML))
	})
}
