import { defineConfig } from "vite-plus";
import vueDevTools from "vite-plugin-vue-devtools";
import compression from "vite-plugin-compression";
import vue from "@vitejs/plugin-vue";
import tailwindcss from "@tailwindcss/vite";
import { VitePWA } from "vite-plugin-pwa";
import { createHtmlPlugin } from "vite-plugin-html";
import { APP_CONFIG } from "./src/config/app";

// https://vite.dev/config/
export default defineConfig({
  fmt: {},
  lint: {
    jsPlugins: [
      { name: "vite-plus", specifier: "vite-plus/oxlint-plugin" },
      "@shadcn/lint", // 在 Oxlint 下可用于 .ts 文件中的 cva/cn 检查
    ],
    rules: {
      "vite-plus/prefer-vite-plus-imports": "error",
      "shadcn/no-restyle": ["error", { allow: ["layout"] }],
      "shadcn/no-raw-colors": "error",
      "shadcn/no-arbitrary-values": ["error", { allow: ["layout"] }],
      "shadcn/no-inline-styles": "error",
      "shadcn/no-unknown-classes": "warn",
      "shadcn/require-static-classes": "error",
    },
    options: { typeAware: true, typeCheck: true },
    ignorePatterns: ["**/*.vue"], // 让 Oxlint 跳过 .vue，避免无效警告
  },
  plugins: [
    vue(),
    // HTML 模板注入
    createHtmlPlugin({
      inject: {
        data: {
          title: APP_CONFIG.title,
          description: APP_CONFIG.description,
          themeColor: APP_CONFIG.themeColor,
        },
      },
    }),
    VitePWA({
      registerType: "autoUpdate", // 自动检测更新
      includeAssets: ["favicon.ico", "apple-touch-icon.png", "mask-icon.svg"],
      devOptions: {
        enabled: true,
      },
      manifest: {
        name: APP_CONFIG.name,
        short_name: APP_CONFIG.shortName,
        description: APP_CONFIG.description,
        theme_color: APP_CONFIG.themeColor,
        background_color: APP_CONFIG.backgroundColor,
        display: "standalone",
        icons: [
          {
            src: "favicon-192x192.png",
            // src: 'https://vitejs.dev/pwa-192x192.png', // 临时测试用
            sizes: "192x192",
            type: "image/png",
          },
          {
            src: "favicon-512x512.png",
            // src: 'https://vitejs.dev/pwa-512x512.png', // 临时测试用
            sizes: "512x512",
            type: "image/png",
          },
        ],
      },
      // manifest : false // 使用现有的 manifest.webmanifest 文件
    }),
    // VitePWA({
    //   registerType: 'autoUpdate',
    //   devOptions: {
    //     enabled: true
    //   }
    // }),
    vueDevTools(),
    tailwindcss(),
    compression({
      algorithm: "gzip", // 压缩算法：gzip | brotliCompress
      ext: ".gz", // 生成的文件后缀
      threshold: 0, // 压缩阈值，小于该值时不压缩
      deleteOriginFile: true,
      // filter: /\.(js|css|html|svg|json)$/i, // 只压缩这些类型
      filter: () => true,
      verbose: true, // 打印压缩日志
      compressionOptions: {
        level: 9,
      },
    }),
  ],
  build: {
    rolldownOptions: {
      output: {
        // 强制拆包策略，把 node_modules 里的第三方库拆分成独立文件
        manualChunks(id) {
          if (id.includes("node_modules")) {
            // 把 echarts 单独拆出来，不要跟业务代码混在一起
            if (id.includes("echarts")) {
              return "vendor-echarts";
            }
            return "vendor";
          }
        },
      },
    },
  },
  server: {
    proxy: {
      // 匹配所有以 /metric 开头的请求
      "/metric": {
        // target: "http://127.0.0.1:8080", // 转发给 Go 后端的地址
        target: "http://192.168.0.1:81/", // 转发给 Go 后端的地址
        changeOrigin: true,
        rewrite: (path) => path, // 保持路径不变
      },
      "/dns": {
        // target: "http://127.0.0.1:8080", // 转发给 Go 后端的地址
        target: "http://192.168.0.1:81/", // 转发给 Go 后端的地址
        changeOrigin: true,
        rewrite: (path) => path, // 保持路径不变
      },
    },
  },
});
