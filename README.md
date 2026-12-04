# 频带合拢台

输入 PCM 与分频截止位置、有限长 FIR 的阶数及窗形，对称低通和相对延迟的互补高通分别滤波，检查两支路相加的延迟对齐、响应、峰值和重建残差，导出分频 WAV 与响应。

## 运行

需要 Go 1.22 或更高版本，Linux 或 macOS 均可构建。不需要外部包。

```sh
mkdir -p build
go build -o build/band-crossing .
./build/band-crossing -check
./build/band-crossing -addr 127.0.0.1:8080
```
打开浏览器 http://127.0.0.1:8080 。编辑输入，计算校样并下载产物；载入样例可恢复原始输入。工作流检查使用内置样例和真实 HTTP 处理函数。单元测试建设暂缓。

可上传单声道 PCM16 WAV，或编辑浮点样本，计算后在页面上试听各支路。输入最多 65,536 个样本。
