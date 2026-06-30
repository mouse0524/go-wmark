# go-watermark

一个用 Go 编写的多格式水印工具(明水印 + 暗水印),支持 **8 种文件格式**、**AES-256-GCM 加密**、**目录批量处理**。

## 支持格式

| 格式  | 明水印 | 暗水印 | 暗水印算法 |
|-------|:------:|:------:|-----------|
| PNG   |   是   |   是   | DCT 频域  |
| JPG/JPEG |  是   |   是   | DCT 频域  |
| PDF   |   是   |   是   | 零宽字符  |
| DOCX  |   是   |   是   | 零宽字符  |
| PPTX  |   是   |   是   | 零宽字符  |
| XLSX  |   是   |   是   | 零宽字符  |
| TXT   |   -    |   是   | 零宽字符  |

> 暗水印支持中文、英文、数字、特殊符号、emoji 等任意 UTF-8 文本。

## 功能特性

- **明水印**:支持文本(1/4/9/16/25 宫格布局 + 颜色 + 字号 + 旋转)和图片水印(任意位置 + 透明度)
- **暗水印**:
  - 图片类:基于 8x8 二维 DCT 频域算法,多组中频系数差分嵌入 + 块内投票,抗旋转/裁剪/缩放(为 best-effort)
  - 文档类:基于 Unicode 零宽字符(U+200B/U+200C/U+FEFF) + 文档元数据冗余,100% 无损还原
- **加密**:AES-256-GCM,密钥从口令经 PBKDF2 派生
- **批量**:目录递归扫描 + goroutine 并发处理
- **纯 Go 自实现 DCT**:不依赖 OpenCV/FFmpeg 等原生库

## 安装

### 方式一:从源码编译

```bash
git clone <repo-url> go-watermark
cd go-watermark
go build -o wmark.exe ./cmd/wmark   # Windows
# 或
go build -o wmark ./cmd/wmark       # macOS / Linux
```

### 方式二:`go install`

```bash
go install github.com/fh/go-watermark/cmd/wmark@latest
```

安装后可执行文件位于 `$GOPATH/bin/wmark`(Windows 默认 `%USERPROFILE%\go\bin\wmark.exe`)。

## 快速开始

### 1. 为图片添加明水印

```bash
wmark visible add -i photo.png -o photo_wm.png -t "机密文档" -g 9 -c "#FF000080"
```

### 2. 为图片添加暗水印(基于 DCT)

```bash
wmark invisible add -i photo.png -o photo_iwm.png -t "员工EMP001" -k "mysecret"
wmark invisible extract -i photo_iwm.png -k "mysecret"
# 输出:员工EMP001
```

### 3. 为 Word 文档添加暗水印(基于零宽字符)

```bash
wmark invisible add -i report.docx -o report_iwm.docx -t "机密 ABC 123 !@#" -k "mysecret"
wmark invisible extract -i report_iwm.docx -k "mysecret"
# 输出:机密 ABC 123 !@#
```

### 4. 批量处理目录

```bash
wmark batch -i ./docs -o ./docs_out -p invisible-add -t "BATCH_TAG" -k "mysecret" --recursive
```

## CLI 参考

### 全局

```bash
wmark --help           # 查看所有子命令
wmark --version        # 查看版本(1.0.0)
```

### `wmark visible add` — 添加明水印

| 简写 | 完整 flag      | 类型    | 默认值      | 说明                              |
|------|----------------|---------|------------|----------------------------------|
| -i   | --input        | string  | 必填       | 输入文件路径                      |
| -o   | --output       | string  | 自动生成   | 输出文件路径(默认 `<name>_wm<ext>`) |
| -t   | --text         | string  | -          | 文本水印内容(--text 与 --image 至少一个) |
|      | --image        | string  | -          | 图片水印路径(png/jpg)             |
| -c   | --color        | string  | `#FF000080` | 文本颜色(十六进制 RGBA)          |
|      | --opacity      | float   | `1.0`      | 图片水印透明度(0-1)              |
|      | --font-size    | int     | `36`       | 文本字号(像素)                   |
| -f   | --font         | string  | -          | TTF 字体文件路径(支持中文)        |
| -g   | --grid         | int     | `9`        | 宫格布局 1/4/9/16/25              |
|      | --tile         | bool    | `false`    | 平铺模式                          |
| -r   | --rotation     | int     | `-30`      | 旋转角度(度)                      |
| -m   | --margin       | int     | `20`       | 边距(像素)                        |

### `wmark invisible add` — 添加暗水印

| 简写 | 完整 flag      | 类型    | 默认值      | 说明                              |
|------|----------------|---------|------------|----------------------------------|
| -i   | --input        | string  | 必填       | 输入文件路径                      |
| -o   | --output       | string  | 自动生成   | 输出文件路径(默认 `<name>_iwm<ext>`) |
| -t   | --text         | string  | 必填       | 暗水印内容(任意 UTF-8 文本)       |
| -k   | --key          | string  | 必填       | 加密口令(用于 AES-256-GCM)        |
| -a   | --algorithm    | string  | `auto`     | 算法 `auto`/`dct`/`zwc`           |
| -s   | --strength     | float   | `30`       | DCT 嵌入强度(仅图片)             |
| -r   | --repeat       | int     | `3`        | 重复嵌入次数(1-10)               |

`--algorithm auto` 时:图片自动选 `dct`,文档自动选 `zwc`。

### `wmark invisible extract` — 提取暗水印

| 简写 | 完整 flag      | 类型    | 默认值      | 说明                              |
|------|----------------|---------|------------|----------------------------------|
| -i   | --input        | string  | 必填       | 输入文件路径                      |
| -k   | --key          | string  | 必填       | 解密口令(必须与嵌入时一致)        |
| -a   | --algorithm    | string  | `auto`     | 算法 `auto`/`dct`/`zwc`           |

提取结果打印到 stdout。

### `wmark batch` — 批量处理

| 简写 | 完整 flag        | 类型    | 默认值           | 说明                              |
|------|------------------|---------|-----------------|----------------------------------|
| -i   | --input          | string  | 必填            | 输入目录                          |
| -o   | --output         | string  | `<input>_out`   | 输出目录                          |
| -p   | --operation      | string  | 必填            | 操作:`visible-add`/`invisible-add`/`invisible-extract` |
| -t   | --text           | string  | -               | 水印文本                          |
| -k   | --key            | string  | 暗水印必填       | 加密口令                          |
|      | --image          | string  | -               | 图片水印路径                      |
| -c   | --color          | string  | `#FF000080`     | 文本水印颜色                      |
| -f   | --font           | string  | -               | TTF 字体文件                      |
|      | --concurrency    | int     | `4`             | 并发 worker 数                    |
|      | --recursive      | bool    | `false`         | 递归处理子目录                    |
| -g   | --grid           | int     | `9`             | 宫格布局                          |

`invisible-extract` 操作会把每个文件的提取结果写入 `<output>/<filename>.txt`。

## 暗水印原理

### 文档类:零宽字符 (ZWC)

利用 Unicode 中 3 个不可见字符实现比特级编码:

| 字符  | Unicode  | 含义         |
|-------|----------|-------------|
| ZWSP  | U+200B   | 比特 0       |
| ZWNJ  | U+200C   | 比特 1       |
| BOM   | U+FEFF   | 帧起止哨兵   |

编码格式:

```
<哨兵> <16-bit 长度> <数据比特> <哨兵>
```

例如字符串 `"Hi"` 的编码结构(每个 bit 一个零宽字符):

```
\uFEFF 00000000 00001000 01001000 00010010 01101101 \uFEFF
        ↑ 长度(2 字节=16 bit)   ↑ 'H'(0x48)   ↑ 'i'(0x69)
```

文档水印特点:
- 100% 无损还原(不修改可见字符)
- 抗复制粘贴、文件另存、跨平台传输
- 不抗"清理零宽字符"的文本编辑器

### 图片类:DCT 频域

1. 将图像分块为 8x8 像素块
2. 对每块做二维 DCT 变换
3. 在中频系数对(如 (1,2)/(2,1)、(1,3)/(3,1))差分嵌入水印比特
4. 重复嵌入多次 + 提取时多块投票
5. 抗 JPEG 压缩、缩放、轻微裁剪和旋转(为 best-effort)

加密流程:`key → PBKDF2 → AES-256 key → AES-GCM(payload) → ZWC/DCT 编码`。

## 使用示例

### 示例 1:中文宫格水印

```bash
wmark visible add -i pic.png -o pic_wm.png \
  -t "机密文件 内部传阅" -g 16 -c "#FF000080" -r -30 --font ./simhei.ttf
```

### 示例 2:对比不同宫格效果

```bash
for g in 1 4 9 16 25; do
  wmark visible add -i pic.png -o pic_g${g}.png -t "DEMO" -g $g
done
```

### 示例 3:PDF 暗水印

```bash
wmark invisible add -i contract.pdf -o contract_iwm.pdf \
  -t "合同号 HT-2026-001  乙方:ACME" -k "signing-2026"
wmark invisible extract -i contract_iwm.pdf -k "signing-2026"
```

### 示例 4:批量递归

```bash
wmark batch -i ./project -o ./project_signed \
  -p invisible-add -t "© Acme Corp 2026" -k "shared-key" \
  --recursive --concurrency 8
```

### 示例 5:批量提取

```bash
wmark batch -i ./received_docs -o ./extracted_texts \
  -p invisible-extract -k "shared-key" --recursive
ls ./extracted_texts/*.txt
```

### 示例 6:错误密钥会失败

```bash
wmark invisible extract -i report_iwm.docx -k "wrong-password"
# 退出码非 0,提示解密失败
```

### 示例 7:抗攻击验证(图片 DCT)

```bash
# 嵌入
wmark invisible add -i lena.png -o lena_iwm.png -t "ROBUST-TEST" -k "k"

# 旋转 5° 攻击(用 imagemagick / 任何图像处理工具)
convert lena_iwm.png -rotate 5 lena_rot5.png

# 提取(可能成功,也可能部分 bit 错误)
wmark invisible extract -i lena_rot5.png -k "k"
```

## 测试

```bash
# 单元测试(8 个包,~3 秒)
go test ./...

# 端到端集成测试(8 格式 × 多场景,~30 秒)
go test -tags integration ./test/... -v

# 编译检查 + 静态分析
go build ./...
go vet ./...
```

## 架构

```
go-watermark/
├── cmd/
│   └── wmark/                # 可执行入口
│       └── main.go
├── internal/
│   ├── cli/                  # Cobra CLI 命令
│   │   ├── root.go           #   根命令
│   │   ├── visible_add.go    #   明水印添加
│   │   ├── invisible_add.go  #   暗水印添加
│   │   ├── invisible_extract.go # 暗水印提取
│   │   └── batch.go          #   批量处理
│   ├── visible/              # 明水印实现
│   │   ├── visible.go        #   路由 + Config
│   │   ├── image.go          #   图片水印
│   │   ├── pdf.go            #   PDF 水印 (pdfcpu)
│   │   ├── docx.go           #   Word 水印 (wordZero)
│   │   ├── pptx.go           #   PPT 水印 (zip+xml)
│   │   ├── xlsx.go           #   Excel 水印 (excelize)
│   │   ├── layout/           #   宫格布局算法
│   │   └── render/           #   文本/图片渲染
│   ├── invisible/            # 暗水印实现
│   │   ├── invisible.go      #   路由 + Config
│   │   ├── image.go          #   图片 DCT 入口
│   │   ├── pdf.go            #   PDF ZWC
│   │   ├── docx.go           #   DOCX ZWC
│   │   ├── pptx.go           #   PPTX ZWC
│   │   ├── xlsx.go           #   XLSX ZWC
│   │   ├── text.go           #   TXT ZWC
│   │   ├── text_common.go    #   共享解码逻辑
│   │   ├── crypto/           #   AES-256-GCM
│   │   ├── zwc/              #   零宽字符编解码
│   │   ├── payload/          #   水印载荷(加密+长度前缀)
│   │   └── image_dct/        #   8x8 DCT 核心
│   │       ├── dct.go        #     正/逆 DCT
│   │       ├── embed.go      #     嵌入
│   │       ├── extract.go    #     提取 + 投票
│   │       └── block.go      #     块划分 + 系数选择
│   ├── format/               # 文件格式检测
│   ├── common/               # 公共类型 + 日志
│   └── batch/                # 目录扫描 + worker 池
└── test/
    ├── integration_test.go   # 端到端集成测试
    └── testdata_helper.go    # 8 格式样本惰性生成
```

## 限制

- **图片暗水印输出为 PNG**:JPEG 重压缩会破坏水印,内部自动转 PNG
- **DCT 抗攻击为 best-effort**:旋转/裁剪/缩放后提取可能部分 bit 错误,不能 100% 还原
- **PDF 提取依赖 pdfcpu**:对扫描型 PDF(纯图片)无法提取 ZWC,需要 PDF 内含可选文本层
- **ZWC 文档水印不抗"清理"**:被某些编辑器(老旧 Word、纯文本清理工具)去除零宽字符后无法提取
- **加密口令不可恢复**:忘记口令则水印数据永久不可读(无后门)

## License

MIT
