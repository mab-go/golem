# Builder: compile static binary (CGO disabled).
FROM golang:1.26.11-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
ARG COMMIT=unknown
ARG DATE=unknown

ENV CGO_ENABLED=0

RUN go build \
	-ldflags "-X github.com/mab-go/golem/internal/version.Version=${VERSION} -X github.com/mab-go/golem/internal/version.Commit=${COMMIT} -X github.com/mab-go/golem/internal/version.Date=${DATE}" \
	-o /golem \
	./cmd/golem

# Memory directory for the runtime image. The distroless image has no shell to
# mkdir with, so create it here and copy it over owned by the runtime user; a
# named volume mounted at /memory then inherits that ownership.
RUN mkdir /memory

# Runtime: minimal image with only the binary.
FROM gcr.io/distroless/static-debian12

COPY --from=builder /golem /golem
COPY --from=builder --chown=65532:65532 /memory /memory

ENV GOLEM_MEMORY_DIR=/memory

USER 65532:65532
ENTRYPOINT ["/golem"]
CMD ["serve"]
