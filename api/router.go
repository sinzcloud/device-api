package api

import "github.com/gin-gonic/gin"

const redocHTML = `<!DOCTYPE html>
<html>
  <head>
    <title>IoT 设备运维平台 API 文档门户</title>
    <meta charset="utf-8"/>
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
      body {
        margin: 0;
        padding: 0;
        font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
      }
      /* 强制清除并大幅缩小右侧栏容器 (RightPanel) 的左右内边距，消除左边大片空白，拉宽代码区 */
      [class*="RightPanel"] {
        padding-left: 10px !important;
        padding-right: 10px !important;
      }

      /* 自定义滚动条样式，替换默认粗灰滚动条 */
      ::-webkit-scrollbar {
        width: 6px;
        height: 6px;
      }
      ::-webkit-scrollbar-track {
        background: #0f172a;
      }
      ::-webkit-scrollbar-thumb {
        background: #334155;
        border-radius: 3px;
      }
      ::-webkit-scrollbar-thumb:hover {
        background: #00adb5;
      }

      /* 优化左侧搜索栏 */
      .menu-content input {
        border-radius: 6px !important;
        border: 1px solid #334155 !important;
        background-color: #1e293b !important;
        color: #f1f5f9 !important;
      }

      /* 仅对当前选中的活跃 Tab 面板内的 pre 代码框进行样式定制，减小 padding */
      .react-tabs__tab-panel--selected pre {
        padding: 8px 12px !important;
        margin: 4px 0 !important;
        border-radius: 6px !important;
        font-size: 13px !important;
        max-height: 420px !important;
        overflow: auto !important;
      }

      /* 强力且彻底地将未选中的 tabpanel 隐藏，以防它们受任何样式干扰塌陷成横线 */
      .react-tabs__tab-panel:not(.react-tabs__tab-panel--selected) {
        display: none !important;
        height: 0 !important;
        padding: 0 !important;
        margin: 0 !important;
        border: none !important;
        overflow: hidden !important;
      }
      
      /* 缩减右边栏及核心板块间的垂直边距 */
      .react-tabs__tab-panel--selected {
        margin-top: 4px !important;
        padding: 5px 12px !important;
      }
      
      div[data-section-id] {
        padding: 15px 0 !important;
      }
      
      /* 缩减接口标题与正文段落之间的多余间隙，并缩进右侧标题以对齐代码框 */
      h2 {
        margin-top: 10px !important;
        margin-bottom: 10px !important;
      }
      h3, .react-tabs {
        margin-top: 10px !important;
        margin-bottom: 10px !important;
        padding-left: 12px !important;
        padding-right: 12px !important;
      }

      /* 强制将“媒体格式”标签与“application/json”下拉框并排一行显示，防止换行 */
      .react-tabs__tab-panel--selected label {
        display: inline-block !important;
        margin-bottom: 0 !important;
        margin-right: 8px !important;
        vertical-align: middle !important;
      }
      .react-tabs__tab-panel--selected select,
      .react-tabs__tab-panel--selected div[class*="Dropdown"] {
        display: inline-block !important;
        vertical-align: middle !important;
        width: auto !important;
      }
    </style>
  </head>
  <body>
    <div id="redoc-container"></div>
    <script src="/redoc.standalone.js"> </script>
    <script>
      function translateRedoc() {
          const translations = {
              "Download OpenAPI specification:": "下载 OpenAPI 接口描述文件: ",
              "Download": "下载",
              "Responses": "返回响应 (Responses)",
              "Request samples": "请求参数示例",
              "Response samples": "返回参数示例",
              "Content type": "媒体格式",
              "Payload": "请求负载 (Payload)",
              "required": "必填",
              "REQUEST BODY SCHEMA:": "请求体 Schema 定义:",
              "API docs by Redocly": "基于 Redoc 离线引擎构建"
          };

          function walk(node) {
              if (node.nodeType === Node.ELEMENT_NODE) {
                  // 1. 抓取并美化“复制”按钮，使用精致的 SVG 图标替换纯文本
                  if (node.tagName === 'BUTTON' && (node.textContent === 'Copy' || node.textContent === 'Copied!')) {
                      if (node.textContent === 'Copy') {
                          node.innerHTML = '<svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="margin-right: 4px; vertical-align: middle;"><rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path></svg><span style="vertical-align: middle;">复制</span>';
                      } else if (node.textContent === 'Copied!') {
                          node.innerHTML = '<svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="#10b981" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="margin-right: 4px; vertical-align: middle;"><polyline points="20 6 9 17 4 12"></polyline></svg><span style="vertical-align: middle; color: #10b981; font-weight: bold;">已复制</span>';
                      }
                      
                      // 注入现代化小按钮样式
                      node.style.backgroundColor = '#334155';
                      node.style.color = '#cbd5e1';
                      node.style.border = '1px solid #475569';
                      node.style.borderRadius = '4px';
                      node.style.padding = '3px 8px';
                      node.style.cursor = 'pointer';
                      node.style.fontSize = '12px';
                      node.style.transition = 'all 0.2s';
                      
                      node.onmouseenter = () => {
                          node.style.backgroundColor = '#00adb5';
                          node.style.color = '#ffffff';
                          node.style.borderColor = '#00adb5';
                      };
                      node.onmouseleave = () => {
                          node.style.backgroundColor = '#334155';
                          node.style.color = '#cbd5e1';
                          node.style.borderColor = '#475569';
                      };
                      return;
                  }

                  if (node.tagName === 'INPUT' && node.placeholder === 'Search...') {
                      node.placeholder = '搜索接口...';
                  }
                  
                  for (let child of node.childNodes) {
                      walk(child);
                  }
              } else if (node.nodeType === Node.TEXT_NODE) {
                  let text = node.nodeValue.trim();
                  for (let key in translations) {
                      if (text === key) {
                          node.nodeValue = translations[key];
                          break;
                      } else if (text.startsWith(key)) {
                          node.nodeValue = text.replace(key, translations[key]);
                          break;
                      }
                  }
              }
          }

          walk(document.body);

          const observer = new MutationObserver((mutations) => {
              observer.disconnect();
              for (let mutation of mutations) {
                  for (let addedNode of mutation.addedNodes) {
                      walk(addedNode);
                  }
              }
              observer.observe(document.body, { childList: true, subtree: true });
          });

          observer.observe(document.body, { childList: true, subtree: true });
      }

      // 定义高级科技感主题色系
      const themeOptions = {
          disableSearch: false,
          hideHostname: false,
          expandResponses: "200,201",
          theme: {
              colors: {
                  primary: {
                      main: "#00adb5"  // 科技蓝绿品牌色
                  },
                  success: {
                      main: "#10b981"
                  },
                  warning: {
                      main: "#f59e0b"
                  },
                  error: {
                      main: "#ef4444"
                  },
                  text: {
                      primary: "#0f172a",   // 深 slate 文字
                      secondary: "#475569"
                  }
              },
              sidebar: {
                  backgroundColor: "#0f172a", // 侧边栏为极客深 slate 黑
                  textColor: "#94a3b8",      // 灰蓝非活动文字
                  activeTextColor: "#38bdf8", // 活动菜单项为明亮天蓝
                  width: "280px"
              },
              rightPanel: {
                  backgroundColor: "#1e293b", // 代码块栏为深灰蓝
                  textColor: "#f1f5f9",      // 代码文字浅灰白
                  width: "40%"
              },
              typography: {
                  fontFamily: "system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif",
                  headings: {
                      fontFamily: "system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif",
                      fontWeight: "600"
                  }
              }
          }
      };

      // 初始化 Redoc 并绑定翻译回调
      Redoc.init('/openapi.yaml', themeOptions, document.getElementById('redoc-container'), () => {
          translateRedoc();
      });
    </script>
  </body>
</html>`

func Run() {
	r := gin.Default()

	// 托管 OpenAPI Spec 描述文件与 Redoc 门户（完全本地化/离线运行）
	r.StaticFile("/openapi.yaml", "../device-sdk/openapi.yaml")
	r.StaticFile("/redoc.standalone.js", "./static/redoc.standalone.js")
	r.GET("/docs", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(200, redocHTML)
	})

	r.POST("/login", Login)

	// JWT Protected Routes
	protected := r.Group("/")
	protected.Use(AuthMiddleware())
	{
		protected.GET("/device/list", ListDevices)
		protected.POST("/device/activate", ActivateDevice)
		protected.GET("/device/status/:sn", GetDevice)
		protected.POST("/device/command", SendCommand)
		protected.POST("/ota/deploy", DeployOTA)
		protected.GET("/monitor/stats", GetStats)
	}

	r.Run("127.0.0.1:8080")
}


