FROM golang:1.27-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o / ./cmd/pocketcfo ./cmd/migrate

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /pocketcfo /migrate /
# Not ENTRYPOINT: Fly would put it in front of the release command.
CMD ["/pocketcfo"]
