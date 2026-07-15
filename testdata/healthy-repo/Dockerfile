FROM alpine:3.20

RUN adduser -D app
WORKDIR /app
COPY . .
USER app
CMD ["./server"]
