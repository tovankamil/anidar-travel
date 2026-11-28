package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ServeOpenAPISpec returns the OpenAPI 3.0.3 JSON specification for the Anidar Travel API.
func ServeOpenAPISpec(c *gin.Context) {
	spec := gin.H{
		"openapi": "3.0.3",
		"info": gin.H{
			"title":       "Anidar Travel Smart Ecosystem API",
			"version":     "2.0.0",
			"description": "Shariah-compliant Umroh Travel & Agency FinTech API featuring 5-Pos Zero-Deficit ledger atomicity, Golden Ka'bah Gate, Hybrid Payments, Passport MRZ OCR, and 24/7 Disbursement.",
		},
		"servers": []gin.H{
			{"url": "/", "description": "Current Origin"},
		},
		"components": gin.H{
			"securitySchemes": gin.H{
				"bearerAuth": gin.H{
					"type":         "http",
					"scheme":       "bearer",
					"bearerFormat": "JWT",
				},
			},
		},
		"paths": gin.H{
			"/health": gin.H{
				"get": gin.H{
					"tags":    []string{"Observability"},
					"summary": "Health check & PostgreSQL connectivity status",
					"responses": gin.H{
						"200": gin.H{"description": "Service and database status"},
					},
				},
			},
			"/metrics": gin.H{
				"get": gin.H{
					"tags":    []string{"Observability"},
					"summary": "Prometheus runtime & DB pool metrics",
					"responses": gin.H{
						"200": gin.H{"description": "Prometheus text exposition metrics"},
					},
				},
			},
			"/api/v1/system/summary": gin.H{
				"get": gin.H{
					"tags":    []string{"System"},
					"summary": "5-Pos Zero-Deficit rules & architecture summary",
					"responses": gin.H{
						"200": gin.H{"description": "Business rules and architecture metadata"},
					},
				},
			},
			"/api/v1/auth/login": gin.H{
				"post": gin.H{
					"tags":    []string{"Authentication"},
					"summary": "Authenticate user with email or phone and receive JWT pair",
					"requestBody": gin.H{
						"required": true,
						"content": gin.H{
							"application/json": gin.H{
								"schema": gin.H{
									"type":     "object",
									"required": []string{"identifier", "password"},
									"properties": gin.H{
										"identifier": gin.H{"type": "string"},
										"password":   gin.H{"type": "string"},
									},
								},
							},
						},
					},
					"responses": gin.H{
						"200": gin.H{"description": "Access and refresh tokens"},
						"401": gin.H{"description": "Invalid credentials"},
						"429": gin.H{"description": "Rate limit exceeded"},
					},
				},
			},
			"/api/v1/auth/register": gin.H{
				"post": gin.H{
					"tags":    []string{"Authentication"},
					"summary": "Register a new partner or jamaah account",
					"responses": gin.H{
						"201": gin.H{"description": "Account created"},
						"429": gin.H{"description": "Rate limit exceeded"},
					},
				},
			},
			"/api/v1/agents/dashboard": gin.H{
				"get": gin.H{
					"tags":     []string{"Agency"},
					"summary":  "Authenticated agent dashboard & Blind Tree G1 summary",
					"security": []gin.H{{"bearerAuth": []string{}}},
					"responses": gin.H{
						"200": gin.H{"description": "Agent dashboard data"},
					},
				},
			},
			"/api/v1/packages": gin.H{
				"get": gin.H{
					"tags":     []string{"Umroh Packages"},
					"summary":  "List active Umroh packages",
					"security": []gin.H{{"bearerAuth": []string{}}},
					"responses": gin.H{
						"200": gin.H{"description": "List of Umroh packages"},
					},
				},
			},
			"/api/v1/packages/book": gin.H{
				"post": gin.H{
					"tags":     []string{"Umroh Packages"},
					"summary":  "Book an Umroh package with optional savings & ujroh deduction",
					"security": []gin.H{{"bearerAuth": []string{}}},
					"responses": gin.H{
						"201": gin.H{"description": "Booking created"},
					},
				},
			},
			"/api/v1/payments/va": gin.H{
				"post": gin.H{
					"tags":     []string{"Payments"},
					"summary":  "Generate Virtual Account payment for DP transaction",
					"security": []gin.H{{"bearerAuth": []string{}}},
					"responses": gin.H{
						"200": gin.H{"description": "VA details generated"},
					},
				},
			},
			"/api/v1/disbursements/withdraw": gin.H{
				"post": gin.H{
					"tags":     []string{"Disbursement"},
					"summary":  "Request 24/7 bank payout (requires Golden Ka'bah Badge)",
					"security": []gin.H{{"bearerAuth": []string{}}},
					"responses": gin.H{
						"201": gin.H{"description": "Withdrawal queued"},
						"403": gin.H{"description": "Umrah completion badge required"},
					},
				},
			},
			"/api/v1/admin/disbursements": gin.H{
				"get": gin.H{
					"tags":     []string{"Admin & Finance"},
					"summary":  "List all partner withdrawal requests (Finance / Super Admin)",
					"security": []gin.H{{"bearerAuth": []string{}}},
					"responses": gin.H{
						"200": gin.H{"description": "All partner disbursements"},
					},
				},
			},
			"/api/v1/passports/parse-mrz": gin.H{
				"post": gin.H{
					"tags":     []string{"Compliance & OCR"},
					"summary":  "Parse ICAO 9303 2-line MRZ passport data and validate >= 6 months expiry",
					"security": []gin.H{{"bearerAuth": []string{}}},
					"responses": gin.H{
						"200": gin.H{"description": "Parsed passport & compliance result"},
					},
				},
			},
		},
	}

	c.JSON(http.StatusOK, spec)
}

// ServeSwaggerUI renders an interactive Swagger UI page backed by /openapi.json.
func ServeSwaggerUI(c *gin.Context) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Anidar Travel API — OpenAPI Docs</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
  <style>
    body { margin: 0; background: #EFECE3; font-family: system-ui, -apple-system, sans-serif; }
    .topbar { display: none; }
  </style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = function () {
      SwaggerUIBundle({
        url: '/openapi.json',
        dom_id: '#swagger-ui',
        presets: [SwaggerUIBundle.presets.apis],
        layout: 'BaseLayout'
      });
    };
  </script>
</body>
</html>`
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}
