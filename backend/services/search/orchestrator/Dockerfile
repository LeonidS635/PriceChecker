FROM golang:1.27.2 AS build

WORKDIR /src
ENV CGO_ENABLED=0

COPY go.mod go.sum ./
RUN go mod download

COPY services/search/pkg ./services/search/pkg
COPY services/search/orchestrator ./services/search/orchestrator
RUN go build -mod=readonly -o /out/orchestrator ./services/search/orchestrator/cmd/orchestrator

FROM scratch
COPY --from=build /out/orchestrator /orchestrator
ENTRYPOINT ["/orchestrator"]
