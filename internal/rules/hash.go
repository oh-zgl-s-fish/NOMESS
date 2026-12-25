package rules

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
)

func md5sum(b []byte) []byte       { s := md5.Sum(b); return s[:] }
func hmac256(key, b []byte) []byte { h := hmac.New(sha256.New, key); h.Write(b); return h.Sum(nil) }
func hmac1(key, b []byte) []byte   { h := hmac.New(sha1.New, key); h.Write(b); return h.Sum(nil) }

func sha1Sum(b []byte) []byte   { s := sha1.Sum(b); return s[:] }
func sha256Sum(b []byte) []byte { s := sha256.Sum256(b); return s[:] }
