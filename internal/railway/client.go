package railway

import (
	"errors"
	"net/http"

	"github.com/hasura/go-graphql-client"
)

// Typed parameters for NewClient, mirroring queue.NewDispatcher: each is a distinct type
// so a NewClient(...) call is self-documenting, every field is required at compile time,
// and the arguments can't be passed in the wrong order.
type (
	authTokenParam           struct{ v Token }
	isProjectTokenParam      struct{ v bool }
	baseURLParam             struct{ v string }
	baseSubscriptionURLParam struct{ v string }
)

// AuthToken is the Railway API token the client authenticates with, as returned by
// ParseToken.
func AuthToken(token Token) authTokenParam { return authTokenParam{token} }

// IsProjectToken says whether AuthToken only opens one environment of one project.
func IsProjectToken(is bool) isProjectTokenParam { return isProjectTokenParam{is} }

// BaseURL is the GraphQL HTTP endpoint.
func BaseURL(url string) baseURLParam { return baseURLParam{url} }

// BaseSubscriptionURL is the GraphQL WebSocket endpoint.
func BaseSubscriptionURL(url string) baseSubscriptionURLParam { return baseSubscriptionURLParam{url} }

// NewClient builds a GraphQLClient. Because each parameter is a distinct type (see
// queue.NewDispatcher), every field is required at compile time and can't be passed out
// of order.
func NewClient(
	authToken authTokenParam,
	isProjectToken isProjectTokenParam,
	baseURL baseURLParam,
	baseSubscriptionURL baseSubscriptionURLParam,
) (*GraphQLClient, error) {
	if authToken.v == "" {
		return nil, errors.New("auth token must not be empty")
	}

	httpClient := &http.Client{
		Transport: &authedTransport{
			token:          authToken.v,
			isProjectToken: isProjectToken.v,
			wrapped:        http.DefaultTransport,
		},
	}

	gqlClient := &GraphQLClient{
		AuthToken:           authToken.v,
		IsProjectToken:      isProjectToken.v,
		BaseURL:             baseURL.v,
		BaseSubscriptionURL: baseSubscriptionURL.v,
	}

	if gqlClient.BaseURL != "" {
		gqlClient.Client = graphql.NewClient(gqlClient.BaseURL, httpClient)
	}

	return gqlClient, nil
}
