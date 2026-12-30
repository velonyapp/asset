package transport

import (
	"bytes"
	"errors"
	"io"
	stdhttp "net/http"
	"strings"

	v1 "github.com/velonyapp/asset/gen/api/v1"
	"github.com/velonyapp/asset/internal/conf"
	"github.com/velonyapp/asset/internal/presentation/middleware"
	presentationservice "github.com/velonyapp/asset/internal/presentation/service"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/rs/cors"
	"google.golang.org/genproto/googleapis/api/httpbody"
)

func NewHTTPServer(
	c *conf.Transport,
	imageConf *conf.Image,
	service *presentationservice.API,
	tracing middleware.Tracing,
	metrics middleware.Metrics,
	errorMapper middleware.ErrorMapper,
	validation middleware.Validation,
) *http.Server {
	opts := []http.ServerOption{
		http.Address(c.Http.Address),
		http.Middleware(
			recovery.Recovery(),
			tracing.Middleware(),
			metrics.Middleware(),
			errorMapper.Middleware(),
			validation.Middleware(),
		),
		http.RequestDecoder(func(r *stdhttp.Request, v any) error {
			if body, ok := decodeHTTPBody(v); ok {
				data, err := io.ReadAll(r.Body)
				r.Body = io.NopCloser(bytes.NewBuffer(data))
				if err != nil {
					var maxBytesErr *stdhttp.MaxBytesError
					if errors.As(err, &maxBytesErr) {
						return kerrors.New(
							stdhttp.StatusRequestEntityTooLarge,
							"",
							presentationservice.ErrImageTooLarge.Error(),
						)
					}

					return kerrors.BadRequest("CODEC", err.Error())
				}

				body.ContentType = r.Header.Get("Content-Type")
				body.Data = data
				return nil
			}

			return http.DefaultRequestDecoder(r, v)
		}),
	}

	if len(c.Http.AllowedOrigins) > 0 {
		opts = append(opts, http.Filter(cors.New(cors.Options{
			AllowedOrigins: c.Http.AllowedOrigins,
			AllowedMethods: []string{
				"GET",
				"POST",
				"PUT",
				"PATCH",
				"DELETE",
			},
			AllowedHeaders: []string{
				"Content-Type",
				"Authorization",
			},
		}).Handler))
	}

	opts = append(opts, http.Filter(func(next stdhttp.Handler) stdhttp.Handler {
		return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			if r.Method == stdhttp.MethodPost &&
				strings.HasPrefix(r.URL.Path, "/v1/images/") &&
				strings.HasSuffix(r.URL.Path, ":upload") {
				r.Body = stdhttp.MaxBytesReader(w, r.Body, imageConf.MaxSizeBytes)
			}

			next.ServeHTTP(w, r)
		})
	}))

	if c.Http.Timeout != nil {
		opts = append(opts, http.Timeout(c.Http.Timeout.AsDuration()))
	}

	srv := http.NewServer(opts...)

	v1.RegisterAssetServiceHTTPServer(srv, service)

	return srv
}

func decodeHTTPBody(v any) (*httpbody.HttpBody, bool) {
	switch b := v.(type) {
	case *httpbody.HttpBody:
		return b, b != nil
	case **httpbody.HttpBody:
		if *b == nil {
			*b = &httpbody.HttpBody{}
		}
		return *b, true
	default:
		return nil, false
	}
}
