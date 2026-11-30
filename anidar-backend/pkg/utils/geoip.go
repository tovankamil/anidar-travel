package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	defaultGeoCacheTTL     = 24 * time.Hour
	defaultGeoHTTPTimeout  = 1500 * time.Millisecond
	geoIPAPIEndpointFormat = "http://ip-api.com/json/%s?fields=status,country,countryCode,regionName,city,isp"
)

// GeoLocation represents IP geolocation metadata.
type GeoLocation struct {
	Country     string `json:"country"`
	CountryCode string `json:"country_code"`
	Region      string `json:"region"`
	City        string `json:"city"`
	ISP         string `json:"isp"`
}

// GeoLookupFunc resolves a public IP address to GeoLocation.
type GeoLookupFunc func(ip string) (GeoLocation, error)

type geoCacheEntry struct {
	loc       GeoLocation
	expiresAt time.Time
}

// GeoIPResolver resolves IP addresses to GeoLocation with a thread-safe 24h TTL cache.
type GeoIPResolver struct {
	mu       sync.RWMutex
	cache    map[string]geoCacheEntry
	ttl      time.Duration
	client   *http.Client
	lookupFn GeoLookupFunc
}

// NewGeoIPResolver creates a GeoIPResolver with a 24h TTL cache and 1.5s HTTP timeout.
func NewGeoIPResolver() *GeoIPResolver {
	r := &GeoIPResolver{
		cache:  make(map[string]geoCacheEntry),
		ttl:    defaultGeoCacheTTL,
		client: &http.Client{Timeout: defaultGeoHTTPTimeout},
	}
	r.lookupFn = r.httpLookup
	return r
}

// NewGeoIPResolverWithLookup creates a GeoIPResolver using a custom lookup function (for testing).
func NewGeoIPResolverWithLookup(fn GeoLookupFunc) *GeoIPResolver {
	r := NewGeoIPResolver()
	if fn != nil {
		r.lookupFn = fn
	}
	return r
}

// ExtractGeoFromHeaders extracts geolocation from Cloudflare proxy headers if present.
func ExtractGeoFromHeaders(c *gin.Context) (GeoLocation, bool) {
	if c == nil || c.Request == nil {
		return GeoLocation{}, false
	}

	countryCode := strings.TrimSpace(c.GetHeader("CF-IPCountry"))
	city := strings.TrimSpace(c.GetHeader("CF-IPCity"))
	region := strings.TrimSpace(c.GetHeader("CF-Region"))

	if countryCode == "" && city == "" && region == "" {
		return GeoLocation{}, false
	}
	if strings.EqualFold(countryCode, "XX") {
		return GeoLocation{}, false
	}

	return GeoLocation{
		Country:     countryCode,
		CountryCode: strings.ToUpper(countryCode),
		Region:      region,
		City:        city,
	}, true
}

// ResolveCached returns a cached or local/private GeoLocation without performing external HTTP calls.
func (r *GeoIPResolver) ResolveCached(ipStr string) (GeoLocation, bool) {
	ipStr = strings.TrimSpace(ipStr)
	if ipStr == "" {
		return GeoLocation{}, false
	}
	if loc, ok := checkLocalOrPrivateIP(ipStr); ok {
		return loc, true
	}
	r.mu.RLock()
	entry, found := r.cache[ipStr]
	r.mu.RUnlock()
	if found && time.Now().Before(entry.expiresAt) {
		return entry.loc, true
	}
	return GeoLocation{}, false
}

// Resolve resolves an IP address using local/private detection, 24h TTL cache, and fallback HTTP lookup.
// It never fails or blocks callers for long if offline or rate-limited.
func (r *GeoIPResolver) Resolve(ipStr string) GeoLocation {
	ipStr = strings.TrimSpace(ipStr)
	if ipStr == "" {
		return GeoLocation{}
	}

	if loc, ok := checkLocalOrPrivateIP(ipStr); ok {
		return loc
	}

	// If invalid IP string (and not localhost), skip external HTTP lookup.
	if net.ParseIP(ipStr) == nil {
		return GeoLocation{}
	}

	now := time.Now()
	r.mu.RLock()
	entry, found := r.cache[ipStr]
	r.mu.RUnlock()
	if found && now.Before(entry.expiresAt) {
		return entry.loc
	}

	if r.lookupFn == nil {
		return GeoLocation{}
	}

	loc, err := r.lookupFn(ipStr)
	if err != nil {
		return GeoLocation{}
	}

	r.mu.Lock()
	r.cache[ipStr] = geoCacheEntry{
		loc:       loc,
		expiresAt: now.Add(r.ttl),
	}
	r.mu.Unlock()

	return loc
}

// ResolveWithContext checks Cloudflare headers first (if present for public IPs), then falls back to Resolve.
func (r *GeoIPResolver) ResolveWithContext(c *gin.Context, ipStr string) GeoLocation {
	ipStr = strings.TrimSpace(ipStr)
	if loc, ok := checkLocalOrPrivateIP(ipStr); ok {
		if cfLoc, hasCF := ExtractGeoFromHeaders(c); hasCF {
			return cfLoc
		}
		return loc
	}

	if cfLoc, hasCF := ExtractGeoFromHeaders(c); hasCF {
		// If CF headers provide country/city/region, enrich ISP from cache/lookup if needed or return directly.
		if cfLoc.ISP == "" {
			if resolved := r.Resolve(ipStr); resolved.Country != "" {
				if cfLoc.Country == cfLoc.CountryCode && resolved.Country != "" {
					cfLoc.Country = resolved.Country
				}
				if cfLoc.Region == "" {
					cfLoc.Region = resolved.Region
				}
				if cfLoc.City == "" {
					cfLoc.City = resolved.City
				}
				cfLoc.ISP = resolved.ISP
			}
		}
		return cfLoc
	}

	return r.Resolve(ipStr)
}

func checkLocalOrPrivateIP(ipStr string) (GeoLocation, bool) {
	if strings.EqualFold(ipStr, "localhost") {
		return localNetworkGeo(), true
	}
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return GeoLocation{}, false
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return localNetworkGeo(), true
	}
	return GeoLocation{}, false
}

func localNetworkGeo() GeoLocation {
	return GeoLocation{
		Country:     "Local Network",
		CountryCode: "LOCAL",
		Region:      "Internal",
		City:        "Localhost",
		ISP:         "Private LAN",
	}
}

var arabCountryCodes = map[string]struct{}{
	"SA": {}, "AE": {}, "QA": {}, "KW": {}, "BH": {}, "OM": {}, "YE": {},
	"EG": {}, "JO": {}, "LB": {}, "SY": {}, "IQ": {}, "PS": {}, "MA": {},
	"DZ": {}, "TN": {}, "LY": {}, "SD": {}, "MR": {}, "SO": {}, "DJ": {}, "KM": {},
}

var arabLocaleKeywords = []string{
	"madinah",
	"medina",
	"makkah",
	"mecca",
	"riyadh",
	"jeddah",
}

// LocaleForCountry maps a geolocation's country code, region, and city to a default UI locale ("id", "ar", or "en").
func LocaleForCountry(countryCode, region, city string) string {
	code := strings.ToUpper(strings.TrimSpace(countryCode))
	if code == "ID" {
		return "id"
	}

	if _, isArab := arabCountryCodes[code]; isArab {
		return "ar"
	}

	lowerRegion := strings.ToLower(strings.TrimSpace(region))
	lowerCity := strings.ToLower(strings.TrimSpace(city))
	for _, kw := range arabLocaleKeywords {
		if strings.Contains(lowerCity, kw) || strings.Contains(lowerRegion, kw) {
			return "ar"
		}
	}

	if code == "LOCAL" {
		return "id"
	}

	return "en"
}

func (r *GeoIPResolver) httpLookup(ip string) (GeoLocation, error) {
	endpoint := fmt.Sprintf(geoIPAPIEndpointFormat, url.PathEscape(ip))
	resp, err := r.client.Get(endpoint)
	if err != nil {
		return GeoLocation{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return GeoLocation{}, fmt.Errorf("geoip lookup status %d", resp.StatusCode)
	}

	var payload struct {
		Status      string `json:"status"`
		Country     string `json:"country"`
		CountryCode string `json:"countryCode"`
		RegionName  string `json:"regionName"`
		City        string `json:"city"`
		ISP         string `json:"isp"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return GeoLocation{}, err
	}
	if payload.Status != "success" {
		return GeoLocation{}, errors.New("geoip lookup failed")
	}

	return GeoLocation{
		Country:     payload.Country,
		CountryCode: payload.CountryCode,
		Region:      payload.RegionName,
		City:        payload.City,
		ISP:         payload.ISP,
	}, nil
}
