package server

import (
	"errors"
	"net/http"

	"github.com/Yeqingky/golinks/internal/auth"
	"github.com/gin-gonic/gin"
)

type credentialsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type updateAccountRequest struct {
	Username string  `json:"username"`
	Password *string `json:"password"`
}

func (s *Server) setupStatus(c *gin.Context) {
	required, err := s.auth.SetupRequired(c.Request.Context())
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"required": required})
}

func (s *Server) setup(c *gin.Context) {
	var req credentialsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "请求内容格式不正确")
		return
	}
	session, err := s.auth.Setup(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		s.authError(c, err)
		return
	}
	s.setSessionCookie(c, session.Token)
	c.JSON(http.StatusCreated, gin.H{"username": session.Username})
}

func (s *Server) login(c *gin.Context) {
	var req credentialsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "请求内容格式不正确")
		return
	}
	session, err := s.auth.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		s.authError(c, err)
		return
	}
	s.setSessionCookie(c, session.Token)
	c.JSON(http.StatusOK, gin.H{"username": session.Username})
}

func (s *Server) logout(c *gin.Context) {
	if err := s.auth.Logout(c.Request.Context()); err != nil {
		s.internalError(c, err)
		return
	}
	s.clearSessionCookie(c)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) me(c *gin.Context) {
	username, _ := c.Get(usernameContextKey)
	c.JSON(http.StatusOK, gin.H{"username": username})
}

func (s *Server) updateAccount(c *gin.Context) {
	var req updateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "请求内容格式不正确")
		return
	}
	session, err := s.auth.UpdateAccount(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		s.authError(c, err)
		return
	}
	s.setSessionCookie(c, session.Token)
	c.JSON(http.StatusOK, gin.H{"username": session.Username})
}

func (s *Server) authError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials), errors.Is(err, auth.ErrInvalidSession):
		jsonError(c, http.StatusUnauthorized, err.Error())
	case errors.Is(err, auth.ErrInvalidUsername), errors.Is(err, auth.ErrInvalidPassword):
		jsonError(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, auth.ErrSetupComplete):
		jsonError(c, http.StatusConflict, err.Error())
	default:
		s.internalError(c, err)
	}
}
