package httpapi

import kithttp "github.com/ruoxizhnya/tellurion-kit/auth/httpadapter"

// 本仓的「端点 × 最低角色」策略表（裁-15）。机制在 kit（token 解析 / kind=access /
// 角色 any-of），策略留本仓；新增 / 改名端点必须先改这里，再改路由表。
//
// 口径：读端点 viewer，写端点 trader，规则发布 / 审批 admin。角色是 any-of，
// 因此每档都要把更高角色显式列进来（kit 不做角色排序）。
//
// service 档（裁-17）：`service` 是**服务间**角色（core 代机器调用本仓），不是
// 「比 admin 低一档」的人角色——它与人角色正交，只在**服务间链路**开：
// `POST /api/risk/resolve`（run 前取快照）、`POST /api/risk/events`（run 后回传）
// 与 `POST /api/risk/blacklist/resolve`（按内容哈希读名单）。
// `GET /api/risk/audit`（人操作留痕）、规则管理面（rules / approve）与黑名单复核面
// **不开**——审计、审批与复核是人负责的动作，不该由机器凭证代劳。
//
// ⚠️ 角色 any-of 的两条并存口径：
//   - **人机共用的端点**（resolve / events）：service 必须与 trader / admin 并列写进
//     同一条 Roles，不能替换掉它们——kit 不做角色排序，少了 trader / admin 会让
//     真人调用方被拒。
//   - **只对 core 开放的读端点**（`POST /api/risk/blacklist/resolve`）：Roles 就是
//     `{"service"}`，**不并列人角色**。名单内容带公告时间与有效期（PIT 敏感），
//     不该成为人角色的通用读面；它的唯一调用方是 core 的 `HTTPBlacklistReader`。
//   - 第 2 态（无 JWT secret）下所有 POST 一律 503 `auth_unavailable`（auth.go 的
//     `isWriteRequest`），因此本端点在无 secret 部署里是**关**的——fail-closed，
//     不会因为「无鉴权」退化成公开面。
var riskPolicy = kithttp.MustNewPolicy(map[string]kithttp.Rule{
	// ── 规则管理：写 trader，审批 admin（人操作，不开 service）──
	"POST /api/risk/rules":              {Roles: []string{"trader", "admin"}},
	"PUT /api/risk/rules/{id}":          {Roles: []string{"trader", "admin"}},
	"POST /api/risk/rules/{id}/approve": {Roles: []string{"admin"}},
	"GET /api/risk/rules":               {Roles: []string{"viewer", "trader", "admin"}},

	// ── 快照 / 解析：读 viewer；resolve(latest) 会落快照，按写口径 trader ──
	// resolve 是服务间链路的一条（core 代机器取快照），故并列开 service。
	"POST /api/risk/resolve":                {Roles: []string{"trader", "admin", "service"}},
	"GET /api/risk/snapshots/{hash}":        {Roles: []string{"viewer", "trader", "admin"}},
	"GET /api/risk/snapshots/{hash}/bundle": {Roles: []string{"viewer", "trader", "admin"}},
	"GET /api/risk/audit":                   {Roles: []string{"viewer", "trader", "admin"}},

	// ── 事件回传 / 熔断：写 trader ──
	// events 是服务间链路的另一条（core 代机器回传事件），故并列开 service。
	"POST /api/risk/events":   {Roles: []string{"trader", "admin", "service"}},
	"POST /api/risk/breakers": {Roles: []string{"trader", "admin"}},

	// ── 监控：读 viewer；evaluate 只读不写库，按读口径 ──
	"GET /api/risk/monitor/exposure":  {Roles: []string{"viewer", "trader", "admin"}},
	"GET /api/risk/monitor/alerts":    {Roles: []string{"viewer", "trader", "admin"}},
	"POST /api/risk/monitor/evaluate": {Roles: []string{"viewer", "trader", "admin"}},

	// ── 治理黑名单复核（V-31.P6）：申诉 trader，审批 / 移除 admin，历史读 viewer ──
	// 移除是制度的执法动作，与「审批规则」同档（admin）；申诉是业务侧提交，按写口径 trader。
	// 这四条都不开 service：复核是人负责的动作，机器凭证不代劳。
	//
	// blacklist/resolve 是**另一类**：服务间只读面（core 按内容哈希取名单做 PIT / 闸门），
	// 只对 service 开放，见文件头「只对 core 开放的读端点」。
	"POST /api/risk/blacklist/resolve":                        {Roles: []string{"service"}},
	"POST /api/risk/blacklist/{symbol}/appeals":               {Roles: []string{"trader", "admin"}},
	"POST /api/risk/blacklist/{symbol}/appeals/{seq}/approve": {Roles: []string{"admin"}},
	"POST /api/risk/blacklist/{symbol}/removals":              {Roles: []string{"admin"}},
	"GET /api/risk/blacklist/{symbol}/reviews":                {Roles: []string{"viewer", "trader", "admin"}},
})

// PolicyEntries 返回策略表副本，供守卫测试与路由表双向对拍。
func PolicyEntries() map[string]kithttp.Rule { return riskPolicy.Entries() }
