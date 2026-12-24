# 使用轻量级的 Alpine 镜像作为运行环境
FROM registry.rongma.tech/system/container:alpine

# 维护者信息
LABEL maintainer="EDR Team"

# 安装 sshpass 和 openssh-client（ssh 命令需要）
# set -eux：命令失败时终止构建，输出详细日志
RUN set -eux; \
    # 1. 更新软件源，安装编译必需依赖和 openssh-client
    apk update && apk add --no-cache \
        gcc \
        make \
        musl-dev \
        openssl-dev \
        wget \
        openssh-client \
        git \
        ca-certificates \
        ; \
    # 2. 下载 sshpass 1.09 稳定版源码
    wget -O - https://sourceforge.net/projects/sshpass/files/sshpass-1.09.tar.gz | tar -xz; \
    # 3. 进入源码目录，编译安装
    cd sshpass-1.09; \
    ./configure --prefix=/usr/local; \
    make; \
    make install; \
    # 4. 清理冗余文件：删除源码+卸载编译依赖+清理apk缓存
    cd .. && rm -rf sshpass-1.09; \
    apk del gcc make musl-dev openssl-dev wget; \
    rm -rf /var/cache/apk/*;

# 创建非 root 用户
RUN adduser -D -s /bin/sh appuser

# 创建 SSH 目录并设置权限
RUN mkdir -p /home/appuser/.ssh && \
    chown -R appuser:appuser /home/appuser/.ssh && \
    chmod 700 /home/appuser/.ssh

# 设置工作目录
WORKDIR /app

# 复制二进制文件
COPY projects ./

# 更改文件所有权
RUN chown -R appuser:appuser /app

# 切换到非 root 用户
USER appuser

# 暴露端口
EXPOSE 8080

# 运行应用
CMD ["./projects"]