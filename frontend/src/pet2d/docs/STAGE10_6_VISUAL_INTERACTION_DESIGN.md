# Stage 10.6：视觉互动与 Overlay 恶作剧设计

## 1. 目标与边界

本阶段用纯视觉副本表达轻量恶作剧，并通过用户开关和强度档位控制表现。视觉副本只画在 PetLayer 自己的固定层里，不修改真实 DOM、不读取页面文本、不截图、不克隆业务界面、不拦截点击、不引入 3D，也不新增第三套行为调度循环。

明确延期：Modal/Drawer/Popover 专用恶作剧、与真实面板边缘精确对齐、读取 UIWorldSnapshot、AI 控制视觉副本、长按手势。

## 2. 设计决策

1. 新增第七个 FeatureFlag `visualPlayfulness`，默认 false；旧 v1 数据缺字段时也为 false。设置面板提供总开关和三档强度 `low/medium/high`，默认 `low`。
2. 强度设置放在 `wb-pet-settings`（桌面宠物偏好），属于用户可见表达强度；FeatureFlags 仍只存布尔开关。
3. 视觉副本以 PetLayer 自己的位置为基准，在一个 `pointer-events:none` 的 DOM 节点中渲染 Pet2D 受控 Canvas，复用 `calico-cat` 既有 clip/别名，不扩展动画素材。
4. 只在 PetLayer 既有位置/物理 rAF 循环中按时间戳更新副本位置；不新增 rAF、timer、interval 或第三套行为循环。副本内部 Pet2D 固定 `controlled` 且 `reduced-motion=true`，只显示静态帧，不启动第二套 Canvas 动画。
5. 本轮实际触发来源为用户双击后的 happyJump，以及 AI 意图成功执行；`notice`、`local` 两种类型保留为内部契约但不接入触发。只做轻量视觉表现，不改变动作权限。
6. `reducedMotion=true`、宠物隐藏/关闭、页面隐藏、菜单打开、拖拽中均阻断播放；运行中被打断时立即清除副本。`busy` 本身是 PetLayer 正常动作执行标记，AI 视觉副本在动作执行成功后触发，不额外阻断；若用户交互、菜单或拖拽抢占，仍立即清除。
7. 副本节点 `aria-hidden=true`、`pointer-events:none`，不接收焦点、不改变任何真实业务 DOM 的样式或属性；点击会穿透到下层控件。

## 3. 数据与生命周期

触发记录只包含匿名枚举：触发类型、强度、开始时间、持续时间；不读取坐标之外的业务语义，不写日志、不持久化，不进入 PetEventBus/AI 上下文。

启用关闭流程：关闭总开关或选择关闭强度时立即移除副本、清空触发状态；卸载、关闭宠物、页面隐藏、路由不可见、reducedMotion 开启时走同一清理路径。FeatureFlag 变化通过既有 Provider/Consumer 端口同步到 PetLayer。

## 4. 验证计划

新增 `10.6:core`：默认关闭、FeatureFlag/Consent 契约、设置项、pointer-events、双击触发非交互副本、业务 DOM 不被重写、点击穿透、关闭后立即清理、reducedMotion 下不播放。全量回归沿用 pet runner、`vue-tsc`、`check-ui-tokens`、`vite build`、`git diff --check`。当前未覆盖的项：三档强度的真实视觉差异、复制层焦点、无新增调度器的源码级证明、业务提醒成功和本地自然行为的自动触发。这些属于 Stage 10.6 后续验收范围，不在本轮核心断言中声称已验证。

## 5. 风险与回滚

风险是视觉遮挡和用户干扰，通过默认关闭、强度上限、短暂持续和 `pointer-events:none` 控制。回滚只需关闭 `visualPlayfulness`；代码回滚恢复七个 FeatureFlag 和 PetLayer 原始模板即可。
