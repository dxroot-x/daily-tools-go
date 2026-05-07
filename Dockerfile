FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY daily-tools-go .
COPY template ./template
COPY static ./static
EXPOSE 8080
CMD ["./daily-tools-go"]
