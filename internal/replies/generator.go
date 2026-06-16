package replies

type GuideReply struct {
	Intent       string
	Keyword      string
	ReplyText    string
	GeneratedBy  string
	DefaultScore int
}

func GenerateGuideReply(intent string) GuideReply {
	switch intent {
	case "price":
		return GuideReply{
			Intent:       intent,
			Keyword:      "价格",
			ReplyText:    "可以的，私信我回复「价格」，我把详细信息发你～",
			GeneratedBy:  GeneratedByRule,
			DefaultScore: 80,
		}
	case "signup":
		return GuideReply{
			Intent:       intent,
			Keyword:      "报名",
			ReplyText:    "收到啦，私信我回复「报名」，我发你完整流程～",
			GeneratedBy:  GeneratedByRule,
			DefaultScore: 70,
		}
	case "resource":
		return GuideReply{
			Intent:       intent,
			Keyword:      "资料",
			ReplyText:    "可以，私信我回复「资料」，我把资料发你～",
			GeneratedBy:  GeneratedByRule,
			DefaultScore: 65,
		}
	case "purchase":
		return GuideReply{
			Intent:       intent,
			Keyword:      "购买",
			ReplyText:    "可以了解，私信我回复「购买」，我发你详细方式～",
			GeneratedBy:  GeneratedByRule,
			DefaultScore: 80,
		}
	default:
		return GuideReply{
			Intent:       "general",
			Keyword:      "详情",
			ReplyText:    "方便的话私信我一下，我把详细介绍发你～",
			GeneratedBy:  GeneratedByRule,
			DefaultScore: 60,
		}
	}
}
