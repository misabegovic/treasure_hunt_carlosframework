# A container image for hosting off CARLOS (on CARLOS, `make release` and
# `carlos deploy` ship the binary itself). The app is one static binary
# and a SQLite file: mount a persistent volume at /data, or the database
# and treasure photos are lost on every deploy. docs/decisions.md D-009.
FROM golang:1.26.11 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
	-o /treasurehunt ./cmd/treasurehunt

FROM gcr.io/distroless/static
COPY --from=build /treasurehunt /treasurehunt
VOLUME /data
# Listens on $PORT where the host sets it, else 8080. Console commands
# replace the arguments: `treasurehunt seed rubyconf-austria -db
# /data/treasurehunt.db`.
ENTRYPOINT ["/treasurehunt"]
CMD ["-db", "/data/treasurehunt.db"]
