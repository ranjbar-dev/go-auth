ARG TIMEZONE=Asia/Tehran
ARG BASE_IMAGE=golang:1.24
ARG PRODUCTION_IMAGE=debian:bookworm-slim

# ===== BASE ===== # 

FROM ${BASE_IMAGE} as base

WORKDIR /app

ENV TZ=${TIMEZONE}

RUN ls /usr/share/zoneinfo && cp /usr/share/zoneinfo/Iran /etc/localtime && echo ${TIMEZONE} >  /etc/timezone

COPY go.mod go.mod

COPY go.sum go.sum

RUN go mod download

COPY . .

# ===== BUILDER ===== # 

FROM base AS builder

RUN go build -o ./build/backend ./main.go

# ===== PRODUCTION ===== # 

FROM ${PRODUCTION_IMAGE} AS production

WORKDIR /app

COPY --from=builder /app/backend .

CMD ["./backend"]