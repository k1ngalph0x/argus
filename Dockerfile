# syntax=docker/dockerfile:1.6


FROM node:22-alpine AS ui
WORKDIR /ui
COPY argus-ui/package*.json ./
RUN npm ci
COPY argus-ui/ ./
RUN npm run build


FROM golang:1.25.2-alpine AS build
RUN apk add --no-cache build-base          # for the build toolchain only; fine — this IS alpine
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=ui /ui/dist ./internal/web/dist
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /argus ./cmd/argus

FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=build /argus /argus
COPY --from=build /app/prompts ./prompts
COPY --from=build /app/config ./config
EXPOSE 8080
ENTRYPOINT ["/argus"]