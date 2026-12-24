# build frontend (架构无关，固定在构建机原生平台运行一次，供所有目标平台复用)
FROM --platform=$BUILDPLATFORM node AS web_image

# 华为源
# RUN npm config set registry https://repo.huaweicloud.com/repository/npm/

RUN npm install pnpm@9 -g

WORKDIR /build

COPY ./package.json /build

COPY ./pnpm-lock.yaml /build

RUN pnpm install

COPY . /build

RUN pnpm run build

# build backend
# 最新alpine3.19导致sqlite3编译失败(https://github.com/mattn/go-sqlite3/issues/1164，
# 临时解决方案:https://github.com/mattn/go-sqlite3/pull/1177)
# sun-panel暂时解决方案使用golang:1.21-alpine3.18（因旧版本使用没问题，短期内较稳定） 
# 生成 bindata.go（纯 Go 源码，与架构无关，固定在构建机原生平台运行一次）
FROM --platform=$BUILDPLATFORM golang:1.21-alpine3.18 AS bindata_image

WORKDIR /build

# 先安装 go-bindata 工具（锁定版本，与项目代码解耦）
# 只要版本号不变，此层永久命中构建缓存，避免每次 @latest 重新下载编译
# 注意: go-bindata v3 的模块路径带 /v3 后缀（Go 模块语义化版本规范）
RUN go env -w GO111MODULE=on \
    && export PATH=$PATH:/go/bin \
    && go install github.com/go-bindata/go-bindata/v3/go-bindata@v3.1.3 \
    && go install github.com/elazarl/go-bindata-assetfs/go-bindata-assetfs@v1.0.1

# 再拷贝项目资源并生成 bindata.go
COPY ./service .

# 中国国内源
# RUN sed -i "s@dl-cdn.alpinelinux.org@mirrors.aliyun.com@g" /etc/apk/repositories \
#     && go env -w GOPROXY=https://goproxy.cn,direct

RUN apk add --no-cache bash curl gcc git musl-dev \
    && go-bindata-assetfs -o=assets/bindata.go -pkg=assets assets/...

# build backend（在目标架构下经 QEMU 编译，兼容 CGO/sqlite3；amd64/arm64 均支持）
FROM golang:1.21-alpine3.18 AS server_image

WORKDIR /build

RUN apk add --no-cache bash curl gcc git musl-dev

# 拆分依赖层：先只拷贝 go.mod/go.sum 下载依赖
# 只要依赖清单不变，go mod download 层即可命中缓存（避免改代码时重复下载依赖）
COPY ./service/go.mod ./service/go.sum ./
RUN go env -w GO111MODULE=on \
    && go mod download

# 再拷贝全部源码并编译（只有真正改动 Go 代码时才重跑此层）
COPY ./service .
COPY --from=bindata_image /build/assets/bindata.go ./assets/bindata.go

RUN go env -w GO111MODULE=on \
    && go build -o sun-panel --ldflags="-X sun-panel/global.RUNCODE=release -X sun-panel/global.ISDOCKER=true" main.go



# run_image（锁定 3.18，与构建阶段 musl 版本保持一致，避免 alpine3.19+ 的 sqlite3 兼容问题）
FROM alpine:3.18

WORKDIR /app

COPY --from=web_image /build/dist /app/web

COPY --from=server_image /build/sun-panel /app/sun-panel

# 中国国内源
# RUN sed -i "s@dl-cdn.alpinelinux.org@mirrors.aliyun.com@g" /etc/apk/repositories

EXPOSE 3002

RUN apk add --no-cache bash ca-certificates su-exec tzdata \
    && chmod +x ./sun-panel \
    && ./sun-panel -config-reset

CMD ["./sun-panel"]
