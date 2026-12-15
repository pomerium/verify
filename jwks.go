package verify

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	sdk "github.com/pomerium/sdk-go"
)

const defaultJWKSPath = "/.well-known/pomerium/jwks.json"

// newJWKFetcher returns a JWK fetcher that infers the JWKS endpoint from the
// issuer claim of the unverified JWT, and every key in the fetched set is
// added to the datastore (trust on first use).
func newJWKFetcher(client *http.Client, datastore sdk.JSONWebKeyStore) sdk.JWKFetcherFunc {
	return func(ctx context.Context, tok *jwt.JSONWebToken, keyID string) (*jose.JSONWebKey, error) {
		endpoint, err := jwksEndpointFromIssuer(tok)
		if err != nil {
			return nil, err
		}

		set, err := sdk.FetchJSONWebKeySet(ctx, client, endpoint)
		if err != nil {
			return nil, err
		}

		var found *jose.JSONWebKey
		for i := range set.Keys {
			jwk := set.Keys[i]
			datastore.Add(jwk.KeyID, &jwk)
			if jwk.KeyID == keyID {
				found = &jwk
			}
		}
		if found == nil {
			return nil, sdk.ErrJWKNotFound
		}
		return found, nil
	}
}

// jwksEndpointFromIssuer derives the JWKS endpoint from the JWT's issuer claim.
// A scheme of https is assumed if none is given, and the default Pomerium JWKS
// path is used if the issuer has no path.
func jwksEndpointFromIssuer(tok *jwt.JSONWebToken) (string, error) {
	var claims jwt.Claims
	if err := tok.UnsafeClaimsWithoutVerification(&claims); err != nil {
		return "", fmt.Errorf("couldn't get json web key: %w", err)
	}

	rawURL := claims.Issuer
	if !strings.HasPrefix(rawURL, "https://") && !strings.HasPrefix(rawURL, "http://") {
		rawURL = "https://" + rawURL
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("invalid issuer in JWT: %s", claims.Issuer)
	}
	if u.Path == "" {
		u.Path = defaultJWKSPath
	}
	return u.String(), nil
}
