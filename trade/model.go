package trade

// GoodsDetail 描述交易中的商品，Price 是商品单价的十进制字符串。
type GoodsDetail struct {
	GoodsID        string `json:"goods_id"`
	GoodsName      string `json:"goods_name"`
	Quantity       int64  `json:"quantity"`
	Price          string `json:"price"`
	AlipayGoodsID  string `json:"alipay_goods_id,omitempty"`
	Body           string `json:"body,omitempty"`
	CategoriesTree string `json:"categories_tree,omitempty"`
	GoodsCategory  string `json:"goods_category,omitempty"`
	GoodsEANID     string `json:"goods_ean_id,omitempty"`
	OutItemID      string `json:"out_item_id,omitempty"`
	OutSKUID       string `json:"out_sku_id,omitempty"`
	ShowURL        string `json:"show_url,omitempty"`
}

// SubMerchant 指定收单交易的二级商户。
type SubMerchant struct {
	MerchantID   string `json:"merchant_id"`
	MerchantType string `json:"merchant_type,omitempty"`
}

// ExtendParams 是创建交易时的业务扩展参数。
type ExtendParams struct {
	SysServiceProviderID  string `json:"sys_service_provider_id,omitempty"`
	TradeComponentOrderID string `json:"trade_component_order_id,omitempty"`
	RoyaltyFreeze         string `json:"royalty_freeze,omitempty"`
	HbFqNum               string `json:"hb_fq_num,omitempty"`
	HbFqSellerPercent     string `json:"hb_fq_seller_percent,omitempty"`
	SpecifiedSellerName   string `json:"specified_seller_name,omitempty"`
	CardType              string `json:"card_type,omitempty"`
	CreditExtInfo         string `json:"credit_ext_info,omitempty"`
	IndustryRefluxInfo    string `json:"industry_reflux_info,omitempty"`
	TCInstallmentOrderID  string `json:"tc_installment_order_id,omitempty"`
}
