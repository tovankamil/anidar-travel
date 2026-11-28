package utils

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestGeoIPResolver_LocalAndPrivateIPs(t *testing.T) {
	var lookupCalls atomic.Int32
	resolver := NewGeoIPResolverWithLookup(func(ip string) (GeoLocation, error) {
		lookupCalls.Add(1)
		return GeoLocation{Country: "ShouldNotBeCalled"}, nil
	})

	localIPs := []string{
		"127.0.0.1",
		"::1",
		"10.0.0.5",
		"172.16.10.20",
		"192.168.1.100",
		"169.254.1.1",
		"localhost",
	}

	for _, ip := range localIPs {
		loc := resolver.Resolve(ip)
		assert.Equal(t, "Local Network", loc.Country, "ip=%s", ip)
		assert.Equal(t, "LOCAL", loc.CountryCode, "ip=%s", ip)
		assert.Equal(t, "Internal", loc.Region, "ip=%s", ip)
		assert.Equal(t, "Localhost", loc.City, "ip=%s", ip)
		assert.Equal(t, "Private LAN", loc.ISP, "ip=%s", ip)
	}

	assert.Equal(t, int32(0), lookupCalls.Load(), "local/private IPs must not trigger external lookup")
}

func TestGeoIPResolver_PublicIPAndCacheHit(t *testing.T) {
	var lookupCalls atomic.Int32
	resolver := NewGeoIPResolverWithLookup(func(ip string) (GeoLocation, error) {
		lookupCalls.Add(1)
		return GeoLocation{
			Country:     "Indonesia",
			CountryCode: "ID",
			Region:      "DKI Jakarta",
			City:        "Jakarta",
			ISP:         "PT Telekomunikasi Indonesia",
		}, nil
	})

	// First call: cache miss -> invokes lookup
	loc1 := resolver.Resolve("103.10.10.10")
	assert.Equal(t, "Indonesia", loc1.Country)
	assert.Equal(t, "ID", loc1.CountryCode)
	assert.Equal(t, "DKI Jakarta", loc1.Region)
	assert.Equal(t, "Jakarta", loc1.City)
	assert.Equal(t, "PT Telekomunikasi Indonesia", loc1.ISP)
	assert.Equal(t, int32(1), lookupCalls.Load())

	// Second call: cache hit -> does NOT invoke lookup again
	loc2 := resolver.Resolve("103.10.10.10")
	assert.Equal(t, loc1, loc2)
	assert.Equal(t, int32(1), lookupCalls.Load())
}

func TestGeoIPResolver_LookupFailureDoesNotFail(t *testing.T) {
	resolver := NewGeoIPResolverWithLookup(func(ip string) (GeoLocation, error) {
		return GeoLocation{}, errors.New("network timeout")
	})

	loc := resolver.Resolve("8.8.8.8")
	assert.Equal(t, GeoLocation{}, loc)
}

func TestExtractGeoFromHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("CF-IPCountry", "ID")
	req.Header.Set("CF-Region", "West Java")
	req.Header.Set("CF-IPCity", "Bandung")
	c.Request = req

	loc, ok := ExtractGeoFromHeaders(c)
	assert.True(t, ok)
	assert.Equal(t, "ID", loc.CountryCode)
	assert.Equal(t, "West Java", loc.Region)
	assert.Equal(t, "Bandung", loc.City)
}
