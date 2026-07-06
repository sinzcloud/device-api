package repository

import (
	"database/sql"
	"log"
	"sync"
)

var mu sync.RWMutex

// In-memory fallback map
var devicesMem = map[string]map[string]any{
	"SN001": {"status": "ONLINE", "version": "v1.0"},
	"SN002": {"status": "OFFLINE", "version": "v1.0"},
	"SN003": {"status": "ONLINE", "version": "v1.1"},
}

func ListDevices() map[string]map[string]any {
	if DB != nil {
		rows, err := DB.Query("SELECT sn, status, version FROM devices")
		if err == nil {
			defer rows.Close()
			res := make(map[string]map[string]any)
			for rows.Next() {
				var sn, status, version string
				if err := rows.Scan(&sn, &status, &version); err == nil {
					res[sn] = map[string]any{
						"status":  status,
						"version": version,
					}
				}
			}
			return res
		}
		log.Printf("DB error in ListDevices: %v. Falling back to memory.\n", err)
	}

	mu.RLock()
	defer mu.RUnlock()
	res := make(map[string]map[string]any)
	for k, v := range devicesMem {
		res[k] = make(map[string]any)
		for subK, subV := range v {
			res[k][subK] = subV
		}
	}
	return res
}

func GetDevice(sn string) map[string]any {
	if DB != nil {
		var status, version string
		err := DB.QueryRow("SELECT status, version FROM devices WHERE sn = $1", sn).Scan(&status, &version)
		if err == nil {
			return map[string]any{
				"status":  status,
				"version": version,
			}
		} else if err != sql.ErrNoRows {
			log.Printf("DB error in GetDevice: %v. Falling back to memory.\n", err)
		} else {
			return nil
		}
	}

	mu.RLock()
	defer mu.RUnlock()
	v, exists := devicesMem[sn]
	if !exists {
		return nil
	}
	res := make(map[string]any)
	for k, val := range v {
		res[k] = val
	}
	return res
}

func ActivateDevice(sn string) string {
	if DB != nil {
		_, err := DB.Exec("INSERT INTO devices (sn, status, version) VALUES ($1, 'ONLINE', 'v1.0') ON CONFLICT (sn) DO UPDATE SET status = 'ONLINE'", sn)
		if err == nil {
			return "设备激活: " + sn
		}
		log.Printf("DB error in ActivateDevice: %v. Falling back to memory.\n", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if _, exists := devicesMem[sn]; !exists {
		devicesMem[sn] = make(map[string]any)
	}
	devicesMem[sn]["status"] = "ONLINE"
	if _, hasVersion := devicesMem[sn]["version"]; !hasVersion {
		devicesMem[sn]["version"] = "v1.0"
	}
	return "设备激活: " + sn
}

func SendCommand(sn, cmd string) string {
	return "命令[" + cmd + "]已发送到设备 " + sn
}

func DeployOTA(version string) string {
	if DB != nil {
		_, err := DB.Exec("UPDATE devices SET version = $1", version)
		if err == nil {
			return "OTA升级完成 -> " + version
		}
		log.Printf("DB error in DeployOTA: %v. Falling back to memory.\n", err)
	}

	mu.Lock()
	defer mu.Unlock()
	for k := range devicesMem {
		devicesMem[k]["version"] = version
	}
	return "OTA升级完成 -> " + version
}

func GetStats() (online int, offline int) {
	if DB != nil {
		rows, err := DB.Query("SELECT status, COUNT(*) FROM devices GROUP BY status")
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var status string
				var count int
				if err := rows.Scan(&status, &count); err == nil {
					if status == "ONLINE" {
						online = count
					} else {
						offline += count
					}
				}
			}
			return online, offline
		}
		log.Printf("DB error in GetStats: %v. Falling back to memory.\n", err)
	}

	mu.RLock()
	defer mu.RUnlock()
	for _, v := range devicesMem {
		if v["status"] == "ONLINE" {
			online++
		} else {
			offline++
		}
	}
	return
}

func UpdateDevice(sn string, status string) {
	if DB != nil {
		_, err := DB.Exec("UPDATE devices SET status = $1 WHERE sn = $2", status, sn)
		if err == nil {
			return
		}
		log.Printf("DB error in UpdateDevice: %v. Falling back to memory.\n", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if _, exists := devicesMem[sn]; exists {
		devicesMem[sn]["status"] = status
	}
}


