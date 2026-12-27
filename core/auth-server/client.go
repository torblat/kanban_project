package main

import "time"

type Client struct {
	ClientID                string
	ClientName              string
	ClientType              CType
	ClientSecretHash        *string
	Description             *string
	RedirectUris            []string
	GrantTypes              []GrantT
	ResponseTypes           []Code
	AllowedScopes           []string
	TokenEndpointAuthMethod Token
	Active                  bool
	CreatedAt               time.Time
	UpdatedAt               time.Time
}
type GrantT string
type Code string
type CType string
type Token string

const (
	public             CType  = "public"
	confidential       CType  = "confidential"
	authorization_code GrantT = "authorization_code"
	refresh_token      GrantT = "refresh_token"
	device_code        GrantT = "urn:ietf:params:oauth:grant-type:device_code"
	token_exchange     GrantT = "urn:ietf:params:oauth:grant-type:token-exchange"
	code               Code   = "code"
	tconfidential      Token  = "client_secret_post"
	tpublic            Token  = "none"
)
