FROM --platform=$BUILDPLATFORM golang:1.27-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY db/ db/
COPY internal/ internal/
COPY *.go manage.html markdown.html llm-cost-calculator.html ./
ENV CGO_ENABLED=0
RUN go test ./...
ARG TARGETARCH
RUN GOOS=linux GOARCH=$TARGETARCH go build -trimpath -o /pages . && mkdir /data

FROM scratch
COPY --from=build /pages /pages
COPY --from=build --chown=10001:10001 /data /data
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/pages"]
CMD ["-addr", ":8080", "-db", "/data/storage.sqlite"]
