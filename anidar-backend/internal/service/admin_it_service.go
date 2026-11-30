package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"anidar-backend/internal/domain"
	"anidar-backend/internal/middleware"
	"anidar-backend/pkg/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrTableNotFound    = errors.New("tabel tidak ditemukan di skema public")
	ErrInvalidColumn    = errors.New("kolom tidak valid untuk tabel ini")
	ErrInvalidIPAddress = errors.New("format alamat IP tidak valid")
	ErrRowNotFound      = errors.New("baris data tidak ditemukan")
	ErrNoFieldsToUpdate = errors.New("tidak ada kolom yang valid untuk diperbarui")
	ErrInvalidUserID    = errors.New("format user_id tidak valid")
	ErrUserNotFound     = errors.New("pengguna tidak ditemukan")
)

type AdminITService interface {
	GetTelemetry(ctx context.Context) (*domain.ServerTelemetry, error)
	ListActivityLogs(ctx context.Context, page, limit int, search string) ([]domain.ActivityLog, int64, error)
	ListWafEvents(ctx context.Context, limit, offset int, threatType string) ([]domain.WafEvent, int64, error)
	ListBlockedIPs(ctx context.Context) ([]domain.BlockedIP, error)
	BlockIP(ctx context.Context, ip, reason, adminName string) (*domain.BlockedIP, error)
	UnblockIP(ctx context.Context, ip string) error
	ListTables(ctx context.Context) ([]domain.DBTableInfo, error)
	GetTableRows(ctx context.Context, table string, page, limit int, search string) (*domain.DBTableRowsResponse, error)
	InsertRow(ctx context.Context, table string, data map[string]interface{}) (map[string]interface{}, error)
	UpdateRow(ctx context.Context, table string, id string, data map[string]interface{}) (map[string]interface{}, error)
	DeleteRow(ctx context.Context, table string, id string) error
	GetMyMenus(ctx context.Context, role string) (*domain.RBACMyMenusResponse, error)
	GetRBACMatrix(ctx context.Context) (*domain.RBACMatrixResponse, error)
	UpdateRBACMatrix(ctx context.Context, permissions map[string]map[string]bool, updatedBy string) (*domain.RBACMatrixResponse, error)
	SetUserActiveStatus(ctx context.Context, userID string, active bool) (*domain.User, error)
	ResolveClientGeo(ip string) utils.GeoLocation
}

type adminITService struct {
	db           *gorm.DB
	geoResolver  *utils.GeoIPResolver
	cpuMu        sync.Mutex
	prevCPUTime  uint64
	prevCPUIdle  uint64
	rbacMu       sync.RWMutex
	rbacFallback map[string]map[string]bool
}

// NewAdminITService instantiates a new AdminITService.
func NewAdminITService(db *gorm.DB) AdminITService {
	return &adminITService{
		db:           db,
		geoResolver:  utils.NewGeoIPResolver(),
		rbacFallback: domain.DefaultRBACMatrix(),
	}
}

func (s *adminITService) GetTelemetry(ctx context.Context) (*domain.ServerTelemetry, error) {
	uptimeSec, totalReqs, clientErrs, serverErrs := middleware.GetObservabilitySnapshot()

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	allocMB := round2(float64(mem.Alloc) / (1024 * 1024))
	sysMB := round2(float64(mem.Sys) / (1024 * 1024))

	hostTotalMB, hostUsedMB, hostMemPct := readHostMemoryMB(allocMB, sysMB)
	cpuPct := s.readCPUPercent()

	var rps float64
	var history []domain.TrafficPoint
	var topIPs []domain.IPTrafficStat
	var ddosAlert bool

	if waf := middleware.GetDefaultWAF(); waf != nil {
		rps, history, topIPs = waf.GetTrafficSnapshot()
		ddosAlert = waf.IsDDoSAlert()
	}

	geo := s.geoResolver
	if waf := middleware.GetDefaultWAF(); waf != nil && waf.GeoResolver() != nil {
		geo = waf.GeoResolver()
	}
	if geo != nil {
		for i := range topIPs {
			loc := geo.Resolve(topIPs[i].IPAddress)
			topIPs[i].Country = loc.Country
			topIPs[i].CountryCode = loc.CountryCode
			topIPs[i].Region = loc.Region
			topIPs[i].City = loc.City
			topIPs[i].ISP = loc.ISP
		}
	}

	var openConns, inUseConns, idleConns int
	var blockedCount, wafCount int64

	if s.db != nil {
		if sqlDB, err := s.db.DB(); err == nil {
			stats := sqlDB.Stats()
			openConns = stats.OpenConnections
			inUseConns = stats.InUse
			idleConns = stats.Idle
		}
		_ = s.db.WithContext(ctx).Model(&domain.BlockedIP{}).Count(&blockedCount).Error
		_ = s.db.WithContext(ctx).Model(&domain.WafEvent{}).Count(&wafCount).Error
	}

	return &domain.ServerTelemetry{
		CPUPercent:       round2(cpuPct),
		NumCPU:           runtime.NumCPU(),
		NumGoroutines:    runtime.NumGoroutine(),
		MemoryAllocMB:    allocMB,
		MemorySysMB:      sysMB,
		HostMemTotalMB:   round2(hostTotalMB),
		HostMemUsedMB:    round2(hostUsedMB),
		HostMemPercent:   round2(hostMemPct),
		UptimeSeconds:    round2(uptimeSec),
		RequestsPerSec:   round2(rps),
		TotalRequests:    totalReqs,
		TotalClientErrs:  clientErrs,
		TotalServerErrs:  serverErrs,
		DDoSAlert:        ddosAlert,
		ActiveBlockedIPs: blockedCount,
		TotalWafEvents:   wafCount,
		DBOpenConns:      openConns,
		DBInUseConns:     inUseConns,
		DBIdleConns:      idleConns,
		TrafficHistory:   history,
		TopIPs:           topIPs,
	}, nil
}

func (s *adminITService) readCPUPercent() float64 {
	if runtime.GOOS == "linux" {
		if data, err := os.ReadFile("/proc/stat"); err == nil {
			lines := strings.Split(string(data), "\n")
			for _, line := range lines {
				if strings.HasPrefix(line, "cpu ") {
					fields := strings.Fields(line)
					if len(fields) >= 5 {
						var total, idle uint64
						for i := 1; i < len(fields); i++ {
							val, _ := strconv.ParseUint(fields[i], 10, 64)
							total += val
							if i == 4 || i == 5 { // idle + iowait
								idle += val
							}
						}
						s.cpuMu.Lock()
						prevTotal := s.prevCPUTime
						prevIdle := s.prevCPUIdle
						s.prevCPUTime = total
						s.prevCPUIdle = idle
						s.cpuMu.Unlock()

						if prevTotal > 0 && total > prevTotal {
							deltaTotal := float64(total - prevTotal)
							deltaIdle := float64(idle - prevIdle)
							pct := ((deltaTotal - deltaIdle) / deltaTotal) * 100.0
							if pct < 0 {
								pct = 0
							}
							if pct > 100 {
								pct = 100
							}
							return pct
						}
					}
					break
				}
			}
		}
		if data, err := os.ReadFile("/proc/loadavg"); err == nil {
			fields := strings.Fields(string(data))
			if len(fields) > 0 {
				if load1, err := strconv.ParseFloat(fields[0], 64); err == nil {
					pct := (load1 / float64(runtime.NumCPU())) * 100.0
					return math.Min(100.0, math.Max(0, pct))
				}
			}
		}
	}

	// Cross-platform fallback based on active goroutines relative to CPU cores
	est := (float64(runtime.NumGoroutine()) / float64(runtime.NumCPU()*8)) * 100.0
	return math.Min(100.0, math.Max(1.0, est))
}

func readHostMemoryMB(allocMB, sysMB float64) (totalMB, usedMB, pct float64) {
	if runtime.GOOS == "linux" {
		if data, err := os.ReadFile("/proc/meminfo"); err == nil {
			var memTotalKB, memAvailKB float64
			for _, line := range strings.Split(string(data), "\n") {
				fields := strings.Fields(line)
				if len(fields) < 2 {
					continue
				}
				val, err := strconv.ParseFloat(fields[1], 64)
				if err != nil {
					continue
				}
				switch fields[0] {
				case "MemTotal:":
					memTotalKB = val
				case "MemAvailable:":
					memAvailKB = val
				}
			}
			if memTotalKB > 0 {
				totalMB = memTotalKB / 1024.0
				usedMB = (memTotalKB - memAvailKB) / 1024.0
				pct = (usedMB / totalMB) * 100.0
				return totalMB, usedMB, pct
			}
		}
	}
	if sysMB > 0 {
		return sysMB, allocMB, (allocMB / sysMB) * 100.0
	}
	return 0, 0, 0
}

func (s *adminITService) ListActivityLogs(ctx context.Context, page, limit int, search string) ([]domain.ActivityLog, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	query := s.db.WithContext(ctx).Model(&domain.ActivityLog{})
	if s := strings.TrimSpace(search); s != "" {
		like := "%" + s + "%"
		query = query.Where(
			"username ILIKE ? OR ip_address ILIKE ? OR path ILIKE ? OR action ILIKE ? OR role ILIKE ?",
			like, like, like, like, like,
		)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var logs []domain.ActivityLog
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}

func (s *adminITService) ListWafEvents(ctx context.Context, limit, offset int, threatType string) ([]domain.WafEvent, int64, error) {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	query := s.db.WithContext(ctx).Model(&domain.WafEvent{})
	if t := strings.TrimSpace(threatType); t != "" {
		query = query.Where("threat_type = ?", t)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var events []domain.WafEvent
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&events).Error; err != nil {
		return nil, 0, err
	}

	return events, total, nil
}

func (s *adminITService) ListBlockedIPs(ctx context.Context) ([]domain.BlockedIP, error) {
	var ips []domain.BlockedIP
	if err := s.db.WithContext(ctx).Order("created_at DESC").Find(&ips).Error; err != nil {
		return nil, err
	}
	return ips, nil
}

func (s *adminITService) BlockIP(ctx context.Context, ip, reason, adminName string) (*domain.BlockedIP, error) {
	ip = strings.TrimSpace(ip)
	if net.ParseIP(ip) == nil {
		return nil, ErrInvalidIPAddress
	}
	if strings.TrimSpace(reason) == "" {
		reason = "Diblokir secara manual oleh Admin IT"
	}

	entry := domain.BlockedIP{
		IPAddress: ip,
		Reason:    reason,
		BlockedBy: adminName,
	}

	err := s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "ip_address"}},
		DoUpdates: clause.AssignmentColumns([]string{"reason", "blocked_by"}),
	}).Create(&entry).Error
	if err != nil {
		return nil, err
	}

	if middleware.DefaultWAF != nil {
		middleware.DefaultWAF.BlockIP(ip)
	}

	var saved domain.BlockedIP
	_ = s.db.WithContext(ctx).Where("ip_address = ?", ip).First(&saved).Error
	return &saved, nil
}

func (s *adminITService) UnblockIP(ctx context.Context, ip string) error {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return ErrInvalidIPAddress
	}

	res := s.db.WithContext(ctx).Where("ip_address = ?", ip).Delete(&domain.BlockedIP{})
	if res.Error != nil {
		return res.Error
	}

	if middleware.DefaultWAF != nil {
		middleware.DefaultWAF.UnblockIP(ip)
	}
	return nil
}

func (s *adminITService) ListTables(ctx context.Context) ([]domain.DBTableInfo, error) {
	var tableNames []string
	err := s.db.WithContext(ctx).Raw(`
		SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = 'public' AND table_type = 'BASE TABLE'
		ORDER BY table_name ASC
	`).Scan(&tableNames).Error
	if err != nil {
		return nil, err
	}

	tables := make([]domain.DBTableInfo, 0, len(tableNames))
	for _, name := range tableNames {
		var count int64
		_ = s.db.WithContext(ctx).Raw(fmt.Sprintf(`SELECT COUNT(*) FROM %s`, quoteIdent(name))).Scan(&count).Error
		tables = append(tables, domain.DBTableInfo{
			Name:     name,
			RowCount: count,
		})
	}
	return tables, nil
}

func (s *adminITService) validateTableAndColumns(ctx context.Context, table string) ([]string, map[string]bool, error) {
	var exists int64
	err := s.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)
		FROM information_schema.tables
		WHERE table_schema = 'public' AND table_type = 'BASE TABLE' AND table_name = ?
	`, table).Scan(&exists).Error
	if err != nil {
		return nil, nil, err
	}
	if exists == 0 {
		return nil, nil, ErrTableNotFound
	}

	var cols []string
	err = s.db.WithContext(ctx).Raw(`
		SELECT column_name
		FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = ?
		ORDER BY ordinal_position ASC
	`, table).Scan(&cols).Error
	if err != nil {
		return nil, nil, err
	}

	colMap := make(map[string]bool, len(cols))
	for _, c := range cols {
		colMap[c] = true
	}
	return cols, colMap, nil
}

func (s *adminITService) GetTableRows(ctx context.Context, table string, page, limit int, search string) (*domain.DBTableRowsResponse, error) {
	cols, colMap, err := s.validateTableAndColumns(ctx, table)
	if err != nil {
		return nil, err
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	qTable := quoteIdent(table)
	whereClause := ""
	var whereArgs []interface{}

	if trimmed := strings.TrimSpace(search); trimmed != "" && len(cols) > 0 {
		like := "%" + trimmed + "%"
		parts := make([]string, 0, len(cols))
		for _, c := range cols {
			if c == "password_hash" {
				continue
			}
			parts = append(parts, fmt.Sprintf("CAST(%s AS TEXT) ILIKE ?", quoteIdent(c)))
			whereArgs = append(whereArgs, like)
		}
		if len(parts) > 0 {
			whereClause = " WHERE " + strings.Join(parts, " OR ")
		}
	}

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM %s%s", qTable, whereClause)
	if err := s.db.WithContext(ctx).Raw(countSQL, whereArgs...).Scan(&total).Error; err != nil {
		return nil, err
	}

	orderClause := ""
	if colMap["created_at"] {
		orderClause = ` ORDER BY "created_at" DESC`
	} else if colMap["id"] {
		orderClause = ` ORDER BY "id" DESC`
	}

	dataSQL := fmt.Sprintf("SELECT * FROM %s%s%s LIMIT ? OFFSET ?", qTable, whereClause, orderClause)
	queryArgs := append(append([]interface{}{}, whereArgs...), limit, offset)

	sqlDB, err := s.db.DB()
	if err != nil {
		return nil, err
	}
	rows, err := sqlDB.QueryContext(ctx, toDollarPlaceholders(dataSQL), queryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultRows, err := scanDynamicRows(rows)
	if err != nil {
		return nil, err
	}

	return &domain.DBTableRowsResponse{
		Table:   table,
		Columns: cols,
		Rows:    resultRows,
		Total:   total,
		Page:    page,
		Limit:   limit,
	}, nil
}

func (s *adminITService) InsertRow(ctx context.Context, table string, data map[string]interface{}) (map[string]interface{}, error) {
	_, colMap, err := s.validateTableAndColumns(ctx, table)
	if err != nil {
		return nil, err
	}

	var insertCols []string
	var placeholders []string
	var args []interface{}

	for k, v := range data {
		if !colMap[k] {
			return nil, fmt.Errorf("%w: %s", ErrInvalidColumn, k)
		}
		if k == "password_hash" && v == "********" {
			continue
		}
		insertCols = append(insertCols, quoteIdent(k))
		placeholders = append(placeholders, "?")
		args = append(args, v)
	}

	if len(insertCols) == 0 {
		return nil, ErrNoFieldsToUpdate
	}

	sqlStr := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s) RETURNING *",
		quoteIdent(table),
		strings.Join(insertCols, ", "),
		strings.Join(placeholders, ", "),
	)

	sqlDB, err := s.db.DB()
	if err != nil {
		return nil, err
	}
	rows, err := sqlDB.QueryContext(ctx, toDollarPlaceholders(sqlStr), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultRows, err := scanDynamicRows(rows)
	if err != nil {
		return nil, err
	}
	if len(resultRows) == 0 {
		return nil, ErrRowNotFound
	}
	return resultRows[0], nil
}

func (s *adminITService) UpdateRow(ctx context.Context, table string, id string, data map[string]interface{}) (map[string]interface{}, error) {
	_, colMap, err := s.validateTableAndColumns(ctx, table)
	if err != nil {
		return nil, err
	}

	var setParts []string
	var args []interface{}

	for k, v := range data {
		if !colMap[k] {
			return nil, fmt.Errorf("%w: %s", ErrInvalidColumn, k)
		}
		if k == "id" || k == "created_at" {
			continue
		}
		if k == "password_hash" && (v == "********" || v == "" || v == nil) {
			continue
		}
		setParts = append(setParts, fmt.Sprintf("%s = ?", quoteIdent(k)))
		args = append(args, v)
	}

	if len(setParts) == 0 {
		return nil, ErrNoFieldsToUpdate
	}

	args = append(args, id)
	sqlStr := fmt.Sprintf(
		`UPDATE %s SET %s WHERE "id" = ? RETURNING *`,
		quoteIdent(table),
		strings.Join(setParts, ", "),
	)

	sqlDB, err := s.db.DB()
	if err != nil {
		return nil, err
	}
	rows, err := sqlDB.QueryContext(ctx, toDollarPlaceholders(sqlStr), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultRows, err := scanDynamicRows(rows)
	if err != nil {
		return nil, err
	}
	if len(resultRows) == 0 {
		return nil, ErrRowNotFound
	}
	return resultRows[0], nil
}

func (s *adminITService) DeleteRow(ctx context.Context, table string, id string) error {
	_, colMap, err := s.validateTableAndColumns(ctx, table)
	if err != nil {
		return err
	}
	if !colMap["id"] {
		return fmt.Errorf("%w: id", ErrInvalidColumn)
	}

	sqlStr := fmt.Sprintf(`DELETE FROM %s WHERE "id" = ?`, quoteIdent(table))
	res := s.db.WithContext(ctx).Exec(sqlStr, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrRowNotFound
	}
	return nil
}

func quoteIdent(ident string) string {
	return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
}

func toDollarPlaceholders(query string) string {
	var b strings.Builder
	b.Grow(len(query) + 16)
	idx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(idx))
			idx++
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

func scanDynamicRows(rows *sql.Rows) ([]map[string]interface{}, error) {
	colNames, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	result := make([]map[string]interface{}, 0)
	for rows.Next() {
		values := make([]interface{}, len(colNames))
		valuePtrs := make([]interface{}, len(colNames))
		for i := range colNames {
			valuePtrs[i] = &values[i]
		}
		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		rowMap := make(map[string]interface{}, len(colNames))
		for i, col := range colNames {
			if col == "password_hash" {
				rowMap[col] = "********"
				continue
			}
			val := values[i]
			if b, ok := val.([]byte); ok {
				rowMap[col] = string(b)
			} else {
				rowMap[col] = val
			}
		}
		result = append(result, rowMap)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func cloneRBACMatrix(src map[string]map[string]bool) map[string]map[string]bool {
	dst := make(map[string]map[string]bool, len(src))
	for role, menus := range src {
		row := make(map[string]bool, len(menus))
		for k, v := range menus {
			row[k] = v
		}
		dst[role] = row
	}
	return dst
}

func (s *adminITService) loadRBACMatrix(ctx context.Context) map[string]map[string]bool {
	s.rbacMu.RLock()
	matrix := cloneRBACMatrix(s.rbacFallback)
	s.rbacMu.RUnlock()

	if s.db != nil {
		var rows []domain.RoleMenuPermission
		if err := s.db.WithContext(ctx).Find(&rows).Error; err == nil && len(rows) > 0 {
			for _, r := range rows {
				if _, ok := matrix[r.Role]; !ok {
					matrix[r.Role] = make(map[string]bool)
				}
				matrix[r.Role][r.MenuKey] = r.IsAllowed
			}
		}
	}

	if _, ok := matrix[domain.RoleAdminIT]; !ok {
		matrix[domain.RoleAdminIT] = make(map[string]bool)
	}
	matrix[domain.RoleAdminIT]["admin_it"] = true

	return matrix
}

func (s *adminITService) GetMyMenus(ctx context.Context, role string) (*domain.RBACMyMenusResponse, error) {
	matrix := s.loadRBACMatrix(ctx)
	rolePerms := matrix[role]

	allowed := make([]string, 0, len(domain.RBACMenuKeys))
	seen := make(map[string]bool, len(domain.RBACMenuKeys))
	for _, menuKey := range domain.RBACMenuKeys {
		if rolePerms != nil && rolePerms[menuKey] {
			allowed = append(allowed, menuKey)
			seen[menuKey] = true
		}
	}

	if role == domain.RoleAdminIT && !seen["admin_it"] {
		allowed = append(allowed, "admin_it")
	}

	return &domain.RBACMyMenusResponse{
		Role:         role,
		AllowedMenus: allowed,
	}, nil
}

func (s *adminITService) GetRBACMatrix(ctx context.Context) (*domain.RBACMatrixResponse, error) {
	matrix := s.loadRBACMatrix(ctx)
	return &domain.RBACMatrixResponse{
		Roles:       domain.RBACRoleDefinitions,
		Menus:       domain.RBACMenuDefinitions,
		Permissions: matrix,
	}, nil
}

func (s *adminITService) UpdateRBACMatrix(ctx context.Context, permissions map[string]map[string]bool, updatedBy string) (*domain.RBACMatrixResponse, error) {
	matrix := s.loadRBACMatrix(ctx)

	validRoles := make(map[string]bool, len(domain.RBACRoles))
	for _, r := range domain.RBACRoles {
		validRoles[r] = true
	}
	validMenus := make(map[string]bool, len(domain.RBACMenuKeys))
	for _, m := range domain.RBACMenuKeys {
		validMenus[m] = true
	}

	for role, menuMap := range permissions {
		if !validRoles[role] {
			continue
		}
		if _, ok := matrix[role]; !ok {
			matrix[role] = make(map[string]bool)
		}
		for menuKey, allowed := range menuMap {
			if !validMenus[menuKey] {
				continue
			}
			matrix[role][menuKey] = allowed
		}
	}

	// Enforce admin_it always retains access to admin_it
	if _, ok := matrix[domain.RoleAdminIT]; !ok {
		matrix[domain.RoleAdminIT] = make(map[string]bool)
	}
	matrix[domain.RoleAdminIT]["admin_it"] = true

	// Persist to in-memory fallback store
	s.rbacMu.Lock()
	s.rbacFallback = cloneRBACMatrix(matrix)
	s.rbacMu.Unlock()

	// Persist to PostgreSQL if available and migrated
	if s.db != nil {
		now := time.Now()
		if strings.TrimSpace(updatedBy) == "" {
			updatedBy = domain.RoleAdminIT
		}
		var records []domain.RoleMenuPermission
		for _, role := range domain.RBACRoles {
			for _, menuKey := range domain.RBACMenuKeys {
				records = append(records, domain.RoleMenuPermission{
					Role:      role,
					MenuKey:   menuKey,
					IsAllowed: matrix[role][menuKey],
					UpdatedBy: updatedBy,
					UpdatedAt: now,
				})
			}
		}
		if len(records) > 0 {
			// Ignore error only if table is not yet migrated (fallback store already updated)
			_ = s.db.WithContext(ctx).Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "role"}, {Name: "menu_key"}},
				DoUpdates: clause.AssignmentColumns([]string{"is_allowed", "updated_by", "updated_at"}),
			}).Create(&records).Error
		}
	}

	return &domain.RBACMatrixResponse{
		Roles:       domain.RBACRoleDefinitions,
		Menus:       domain.RBACMenuDefinitions,
		Permissions: matrix,
	}, nil
}

func (s *adminITService) SetUserActiveStatus(ctx context.Context, userID string, active bool) (*domain.User, error) {
	uid, err := uuid.Parse(strings.TrimSpace(userID))
	if err != nil {
		return nil, ErrInvalidUserID
	}

	res := s.db.WithContext(ctx).Model(&domain.User{}).
		Where("id = ?", uid).
		Updates(map[string]interface{}{
			"is_active":  active,
			"updated_at": time.Now(),
		})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrUserNotFound
	}

	var user domain.User
	if err := s.db.WithContext(ctx).Where("id = ?", uid).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// ResolveClientGeo resolves a client IP using the cached GeoIP resolver first, falling back to active lookup.
func (s *adminITService) ResolveClientGeo(ip string) utils.GeoLocation {
	if s.geoResolver == nil {
		return utils.GeoLocation{}
	}
	if geo, ok := s.geoResolver.ResolveCached(ip); ok && geo.CountryCode != "" {
		return geo
	}
	return s.geoResolver.Resolve(ip)
}
