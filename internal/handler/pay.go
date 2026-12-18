package handler

import (
	"log/slog"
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

	if err := validate.Struct(req); err != nil {
		handleValidationError(w, err)
		return
	}

	if req.Monto <= 0 {
		respondError(w, http.StatusBadRequest, "monto inválido")
		return
	}

	baseURL := h.cfg.BaseURL
	returnURL := req.ReturnURL
	cancelURL := req.CancelURL
	if returnURL == "" {
		returnURL = baseURL + "/pagos"
	}
	if cancelURL == "" {
		cancelURL = baseURL + "/pagos"
	}

	ctx := r.Context()

	orderID, approvalURL, err := h.svc.PayPal.CreatePayment(ctx, req.Monto, returnURL, cancelURL)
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

	pedidoID, err := h.repos.Pedido.Create(ctx, pedido)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar pedido")
		return
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data: struct {
			OrderID     string `json:"orderID"`
			ApprovalURL string `json:"approvalURL"`
			PedidoID    int64  `json:"pedidoID"`
		}{OrderID: orderID, ApprovalURL: approvalURL, PedidoID: pedidoID},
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

	if err := validate.Struct(req); err != nil {
		handleValidationError(w, err)
		return
	}

	ctx := r.Context()

	captureID, err := h.svc.PayPal.CapturePayment(ctx, req.OrderID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al capturar pago")
		return
	}

	pedidoID := req.PedidoID
	if pedidoID > 0 {
		if err := h.repos.Pedido.UpdateStatus(ctx, pedidoID, 2); err != nil {
			slog.Warn("actualizar estado pedido", "pedidoID", pedidoID, "error", err)
		}
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Pago registrado",
		Data: struct {
			CaptureID string `json:"captureID"`
			OrderID   string `json:"orderID"`
		}{CaptureID: captureID, OrderID: req.OrderID},
	})
}

func toMenuPermissionItems(items []struct {
	IDMenu   int    `json:"idmenu" validate:"required"`
	Permisos string `json:"permisos"`
	Permisosp string `json:"permisosp"`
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
	ctx := r.Context()
	prices, err := h.repos.PublicityPrice.ListActiveFormatted(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar precios")
		return
	}

	if prices == nil {
		prices = []model.PublicidadPrecioFormateado{}
	}

	respondSuccess(w, prices)
}

func (h *Handlers) SaveProfileMenus(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDPerfil int    `json:"idperfil" validate:"required"`
		Menus    []struct {
			IDMenu   int    `json:"idmenu" validate:"required"`
			Permisos string `json:"permisos"`
			Permisosp string `json:"permisosp"`
		} `json:"menus" validate:"required"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := validate.Struct(req); err != nil {
		handleValidationError(w, err)
		return
	}

	// The frontend sends permisosp; fall back to permisos
	for i := range req.Menus {
		if req.Menus[i].Permisosp != "" {
			req.Menus[i].Permisos = req.Menus[i].Permisosp
		}
	}

	ctx := r.Context()

	if err := h.repos.Menu.AssignToProfile(ctx, req.IDPerfil, toMenuPermissionItems(req.Menus)); err != nil {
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

	ctx := r.Context()

	existing, err := h.repos.Rsociales.FindByID(ctx, req.ID)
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

	if err := h.repos.Rsociales.Update(ctx, existing); err != nil {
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
		handleValidationError(w, err)
		return
	}

	ctx := r.Context()

	enteID, err := h.repos.Entes.Create(ctx, &model.Ente{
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

	entity := struct {
		ID      int64  `json:"id"`
		Nombre  string `json:"nombre"`
		Siglas  string `json:"siglas"`
		Logo    string `json:"logo"`
		Tipo    string `json:"tipo"`
		RIF     string `json:"rif"`
		Decreto string `json:"decreto"`
	}{
		ID:      enteID,
		Nombre:  req.Nombre,
		Siglas:  req.Siglas,
		Logo:    req.Logo,
		Tipo:    req.Tipo,
		RIF:     req.RIF,
		Decreto: req.Decreto,
	}

	if req.ImpuestoID > 0 {
		if err := h.repos.Entes.AssignTax(ctx, strconv.FormatInt(enteID, 10), req.ImpuestoID); err != nil {
			slog.Warn("asignar impuesto a ente", "enteID", enteID, "error", err)
		}
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Ente creado",
		Data:    entity,
	})
}
