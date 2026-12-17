// Vite 静态资源 URL 导入类型声明（?url 后缀）
declare module '*.webp?url' {
  const src: string
  export default src
}
