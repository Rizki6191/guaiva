FROM golang:1.23-alpine AS build
WORKDIR /src
COPY app/ .
RUN CGO_ENABLED=0 go build -ldflags "-s -w" -o /out/guaiva . && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H=windowsgui" -o /out/guaiva.exe .

FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/ .
COPY app/web web
CMD ["sh","-c","cp guaiva.exe /export/; exec ./guaiva"]
