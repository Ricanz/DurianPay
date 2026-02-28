package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/durianpay/fullstack-boilerplate/internal/entity"
	ah "github.com/durianpay/fullstack-boilerplate/internal/module/auth/handler"
	"github.com/durianpay/fullstack-boilerplate/internal/module/payment/repository"
	puc "github.com/durianpay/fullstack-boilerplate/internal/module/payment/usecase"
	"github.com/durianpay/fullstack-boilerplate/internal/openapigen"
	"github.com/durianpay/fullstack-boilerplate/internal/transport"
	"github.com/golang-jwt/jwt/v5"
)

type APIHandler struct {
	Auth      *ah.AuthHandler
	PayUC     puc.PaymentUsecase
	JwtSecret []byte
}

var _ openapigen.ServerInterface = (*APIHandler)(nil)

func (h *APIHandler) PostDashboardV1AuthLogin(w http.ResponseWriter, r *http.Request) {
	h.Auth.PostDashboardV1AuthLogin(w, r)
}

func (h *APIHandler) GetDashboardV1Payments(w http.ResponseWriter, r *http.Request, body openapigen.GetDashboardV1PaymentsParams) {
	if !h.authenticate(w, r) {
		return
	}

	params := repository.ListParams{}
	if body.Sort != nil {
		params.Sort = string(*body.Sort)
	}
	if body.Status != nil {
		params.Status = strings.TrimSpace(*body.Status)
	}
	if body.Id != nil {
		params.ID = strings.TrimSpace(*body.Id)
	}

	payments, err := h.PayUC.List(params)
	if err != nil {
		transport.WriteError(w, err)
		return
	}

	out := make([]openapigen.Payment, 0, len(payments))
	for _, p := range payments {
		id := p.ID
		merchant := p.Merchant
		status := p.Status
		amt := strconv.FormatInt(p.Amount, 10)
		created := p.CreatedAt
		out = append(out, openapigen.Payment{
			Id:        &id,
			Merchant:  &merchant,
			Status:    &status,
			Amount:    &amt,
			CreatedAt: &created,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(openapigen.PaymentListResponse{Payments: &out})
}

func (h *APIHandler) authenticate(w http.ResponseWriter, r *http.Request) bool {
	authz := r.Header.Get("Authorization")
	if authz == "" {
		transport.WriteAppError(w, entity.ErrorUnauthorized("Unauthenticated: missing or invalid token"))
		return false
	}
	parts := strings.SplitN(authz, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		transport.WriteAppError(w, entity.ErrorUnauthorized("Unauthenticated: missing or invalid token"))
		return false
	}
	jwtStr := strings.TrimSpace(parts[1])
	if jwtStr == "" {
		transport.WriteAppError(w, entity.ErrorUnauthorized("Unauthenticated: missing or invalid token"))
		return false
	}

	parsed, err := jwt.Parse(jwtStr, func(t *jwt.Token) (any, error) {
		return h.JwtSecret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !parsed.Valid {
		transport.WriteAppError(w, entity.ErrorUnauthorized("Unauthenticated: missing or invalid token"))
		return false
	}
	
	// Optional: enforce exp claim if present.
	if claims, ok := parsed.Claims.(jwt.MapClaims); ok {
		if exp, ok := claims["exp"].(float64); ok {
			if time.Now().Unix() > int64(exp) {
				transport.WriteAppError(w, entity.ErrorUnauthorized("Unauthenticated: missing or invalid token"))
				return false
			}
		}
	}
	return true
}
