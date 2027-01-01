FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum *.go *.css *.html ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /pocketcfo .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /pocketcfo /pocketcfo
ENTRYPOINT ["/pocketcfo"]
