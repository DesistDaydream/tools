package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/DesistDaydream/tools/pkg/cloud"
	"github.com/DesistDaydream/tools/pkg/cloud/aliyun"
	"github.com/DesistDaydream/tools/pkg/iputil"
)

var providers = []cloud.Provider{
	&aliyun.Provider{},
}

func main() {
	var (
		providerName = flag.String("provider", "阿里云", "云厂商，支持：阿里云")
		ak           = flag.String("ak", "LTAI5t9aLvcZyrzhDKHHCRLy", "Access Key ID")
		sk           = flag.String("sk", "", "Access Key Secret")
		desc         = flag.String("desc", "", "规则描述")
	)

	flag.Parse()

	if *ak == "" {
		fmt.Println("错误：AK 不能为空")
		flag.Usage()
		os.Exit(1)
	}
	if *sk == "" {
		fmt.Println("错误：SK 不能为空")
		flag.Usage()
		os.Exit(1)
	}
	if *desc == "" {
		fmt.Println("错误：规则描述不能为空")
		flag.Usage()
		os.Exit(1)
	}

	var provider cloud.Provider
	for _, p := range providers {
		if p.Name() == *providerName {
			provider = p
			break
		}
	}
	if provider == nil {
		fmt.Printf("错误：不支持的云厂商: %s\n", *providerName)
		os.Exit(1)
	}

	fmt.Println("正在获取本机公网 IP...")
	ip, err := iputil.PublicIP()
	if err != nil {
		fmt.Printf("错误：获取公网 IP 失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("公网 IP: %s\n", ip)
	fmt.Printf("正在向 %s 的安全组添加规则...\n", provider.Name())

	req := cloud.AddIngressRuleReq{
		AccessKeyID:     *ak,
		AccessKeySecret: *sk,
		IP:              ip,
		Description:     *desc,
	}

	if err := provider.AddIngressRule(req); err != nil {
		fmt.Printf("错误：添加规则失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ 已将 %s 加入 %s 所有安全组的入方向白名单\n", ip, provider.Name())
}
