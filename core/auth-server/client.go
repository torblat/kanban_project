package main

type Client struct {
	ClientID   string
	ClientName string
	ClientType CType
}

type CType string

const (
	public       CType = "public"
	confidential CType = "confidential"
)
