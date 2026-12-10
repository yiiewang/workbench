# workbench run_code 沙箱镜像：python3 + node 合一
#
# 构建：make sandbox-image
# 运行：由 workbench 按 ai.code 配置自动拉起（见 internal/server/aicode.go）
#
# 设计约束：
#   - 只放运行时，不放编译器与多余工具链（容器本身 cap-drop ALL + 只读根；
#     镜像越小，误装意外可执行文件的概率越低）
#   - 不保留 pip / npm 缓存
#   - 预装 numpy：枚举、搜索、数值验证是 run_code 的主要用途，纯 stdlib 做
#     密集循环慢一到两个数量级
FROM node:22-slim AS node

FROM python:3.12-slim

# node 官方镜像与 python:slim 同为 bookworm，可直接拷二进制
COPY --from=node /usr/local/bin/node /usr/local/bin/node
COPY --from=node /usr/local/lib/node_modules/npm /usr/local/lib/node_modules/npm
RUN ln -sf /usr/local/lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm \
 && ln -sf /usr/local/lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx

RUN pip install --no-cache-dir numpy

# 构建期冒烟：两个运行时都必须在，否则镜像不可用（失败即构建失败）
RUN python3 -c "import numpy, sys; print('python', sys.version.split()[0], 'numpy', numpy.__version__)" \
 && node -e "console.log('node', process.version)"

WORKDIR /work
