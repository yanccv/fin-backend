package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/fin-ai/api/internal/middleware"
	"github.com/fin-ai/api/internal/model"
	"github.com/fin-ai/api/internal/repository"
)

type createPaymentRequest struct {
	Monto        float64 `json:"monto" validate:"required"`
	IDServicio   int     `json:"idservicio" validate:"required"`
	IDDServicio  string  `json:"iddservicio"`
	Cantidad     int     `json:"cantidad"`
	ReturnURL    string  `json:"returnURL"`
	CancelURL    string  `json:"cancelURL"`
}

func (h *Handlers) CreatePayPalPayment(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var req createPaymentRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if req.Monto <= 0 {
		respondError(w, http.StatusBadRequest, "monto inválido")
		return
	}

	returnURL := req.ReturnURL
	cancelURL := req.CancelURL
	if returnURL == "" {
		returnURL = fmt.Sprintf("http://%s/pagos", r.Host)
	}
	if cancelURL == "" {
		cancelURL = fmt.Sprintf("http://%s/pagos", r.Host)
	}

	orderID, approvalURL, err := h.svc.PayPal.CreatePayment(req.Monto, returnURL, cancelURL)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al crear pago")
		return
	}

	pedido := &model.Pedido{
		IDUsuario:   claims.ID,
		IDServicio:  req.IDServicio,
		IDDServicio: req.IDDServicio,
		Cantidad:    req.Cantidad,
		Monto:       req.Monto,
		Estatus:     1,
	}

	pedidoID, err := h.repos.Pedido.Create(pedido)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar pedido")
		return
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"orderID":     orderID,
			"approvalURL": approvalURL,
			"pedidoID":    pedidoID,
		},
	})
}

type registerPaymentRequest struct {
	OrderID   string `json:"orderID" validate:"required"`
	PedidoID  int    `json:"pedidoID"`
}

func (h *Handlers) RegisterPayment(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var req registerPaymentRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	captureID, err := h.svc.PayPal.CapturePayment(req.OrderID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al capturar pago")
		return
	}

	_ = captureID

	pedidoID := req.PedidoID
	if pedidoID > 0 {
		_ = h.repos.Pedido.UpdateStatus(pedidoID, 2)
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Pago registrado",
		Data: map[string]interface{}{
			"captureID": captureID,
			"orderID":   req.OrderID,
		},
	})
}

func toMenuPermissionItems(items []struct {
	IDMenu   int    `json:"idmenu" validate:"required"`
	Permisos string `json:"permisos"`
}) []repository.MenuPermissionItem {
	result := make([]repository.MenuPermissionItem, len(items))
	for i, item := range items {
		result[i] = repository.MenuPermissionItem{
			IDMenu:   item.IDMenu,
			Permisos: item.Permisos,
		}
	}
	return result
}

func (h *Handlers) ListFormattedPrices(w http.ResponseWriter, r *http.Request) {
	prices, err := h.repos.PublicityPrice.ListActive()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar precios")
		return
	}

	type formattedPrice struct {
		ID         int     `json:"id"`
		Monto      float64 `json:"monto"`
		MontoFmt   string  `json:"monto_fmt"`
		Dias       int     `json:"dias"`
		IDPseccion int     `json:"idpseccion"`
		Moneda     string  `json:"moneda"`
	}

	result := make([]formattedPrice, 0, len(prices))
	for _, p := range prices {
		result = append(result, formattedPrice{
			ID:         p.ID,
			Monto:      p.Monto,
			MontoFmt:   fmt.Sprintf("$%.2f", p.Monto),
			Dias:       p.Dias,
			IDPseccion: p.IDPseccion,
			Moneda:     "USD",
		})
	}

	respondSuccess(w, result)
}

func (h *Handlers) SaveProfileMenus(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDPerfil int    `json:"idperfil" validate:"required"`
		Menus    []struct {
			IDMenu   int    `json:"idmenu" validate:"required"`
			Permisos string `json:"permisos"`
		} `json:"menus" validate:"required"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := h.repos.Menu.AssignToProfile(req.IDPerfil, toMenuPermissionItems(req.Menus)); err != nil {
		respondError(w, http.StatusInternalServerError, "error al asignar menús")
		return
	}

	respondSuccessMsg(w, "Menús asignados")
}

func (h *Handlers) UpdateSocialNetwork(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID      int    `json:"id" validate:"required"`
		Nombre  string `json:"nombre,omitempty"`
		Estatus int    `json:"estatus"`
		Icon    string `json:"icon,omitempty"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	existing, err := h.repos.Rsociales.FindByID(req.ID)
	if err != nil {
		respondError(w, http.StatusNotFound, "red social no encontrada")
		return
	}

	if req.Nombre != "" {
		existing.Nombre = req.Nombre
	}
	if req.Icon != "" {
		existing.Icon = req.Icon
	}
	existing.Estatus = req.Estatus

	if err := h.repos.Rsociales.Update(existing); err != nil {
		respondError(w, http.StatusInternalServerError, "error al actualizar red social")
		return
	}

	respondSuccessMsg(w, "Red social actualizada")
}

func (h *Handlers) CreateEntityFull(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Nombre     string  `json:"nombre" validate:"required"`
		Siglas     string  `json:"siglas,omitempty"`
		Logo       string  `json:"logo,omitempty"`
		Tipo       string  `json:"tipo,omitempty"`
		RIF        string  `json:"rif,omitempty"`
		Decreto    string  `json:"decreto,omitempty"`
		Direccion  string  `json:"direccion,omitempty"`
		Descuento  float64 `json:"descuento"`
		ImpuestoID int     `json:"impuestoid"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := validate.Struct(req); err != nil {
		respondError(w, http.StatusBadRequest, "datos inválidos")
		return
	}

	enteID, err := h.repos.Entes.Create(&model.Ente{
		Nombre:    req.Nombre,
		Siglas:    req.Siglas,
		Logo:      req.Logo,
		Tipo:      req.Tipo,
		RIF:       req.RIF,
		Decreto:   req.Decreto,
		Direccion: req.Direccion,
	})
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al crear ente")
		return
	}

	entity := map[string]interface{}{
		"id":      enteID,
		"nombre":  req.Nombre,
		"siglas":  req.Siglas,
		"logo":    req.Logo,
		"tipo":    req.Tipo,
		"rif":     req.RIF,
		"decreto": req.Decreto,
	}

	if req.ImpuestoID > 0 {
		if err := h.repos.Entes.AssignTax(strconv.FormatInt(enteID, 10), req.ImpuestoID); err != nil {
			_ = err
		}
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Ente creado",
		Data:    entity,
	})
}
