package constants

// HandleResult 处理结果
type HandleResult int

const (
	NoHandleResult     HandleResult = iota + 1 // 1 未处理
	PassHandleResult                           // 2 通过
	RefuseHandleResult                         // 3 拒绝
	CancelHandleResult                         // 4 撤销
)

// JoinSource 入群来源
type JoinSource int

const (
	SearchJoinSource       JoinSource = iota + 1 // 1 搜索加入
	FriendInviteJoinSource                       // 2 好友邀请
	GroupShareJoinSource                         // 3 群分享链接加入
	SystemAddJoinSource                          // 4 系统添加
)

// RoleLevel 群成员角色等级
type RoleLevel int

const (
	MemberRoleLevel RoleLevel = iota + 1 // 1 普通成员
	AdminRoleLevel                       // 2 管理员
	OwnerRoleLevel                       // 3 群主
)
