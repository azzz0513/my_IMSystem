# 架构图文档

本目录包含 `my_IMSystem` 项目的架构设计图。

## 文件说明

- `architecture.puml`: PlantUML 架构图源码（复刻大厂 PPT 风格）。
- `architecture.md`: 架构设计的文字描述。

## 如何导出图片

### 方法 1：使用 VS Code 插件（推荐）

这是最方便的方法，直接在编辑器中预览和导出。

1.  **安装插件**: 在 VS Code 扩展商店搜索并安装 **PlantUML** (作者: `jebbs`)。
    *   *注意*: 你可能还需要安装 [Graphviz](https://graphviz.org/download/) 才能渲染复杂的图形。
2.  **预览**: 打开 `architecture.puml` 文件，按 `Alt + D` (Mac: `Option + D`) 即可在侧边栏预览。
3.  **导出**:
    *   按 `F1` 或 `Ctrl + Shift + P` 打开命令面板。
    *   输入 `PlantUML: Export Current Diagram`。
    *   选择导出格式（推荐 `png` 或 `svg`）。
    *   导出后的图片通常会生成在当前目录或 `out/` 目录下。

### 方法 2：使用在线工具

如果你不想安装本地环境，可以使用在线渲染服务。

1.  复制 `architecture.puml` 文件的全部内容。
2.  访问 [PlantText](https://www.planttext.com/) 或 [PlantUML Online Server](http://www.plantuml.com/plantuml/uml/)。
3.  将代码粘贴到编辑器中。
4.  点击生成按钮，然后右键保存生成的图片。

### 方法 3：命令行 (CI/CD 集成)

如果你需要在构建流程中自动生成图片：

1.  确保安装了 Java 和 Graphviz。
2.  下载 `plantuml.jar`。
3.  运行命令：
    ```bash
    java -jar plantuml.jar docs/architecture.puml
    ```
