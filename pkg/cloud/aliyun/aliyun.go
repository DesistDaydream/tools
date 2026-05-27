// Package aliyun implements the cloud.Provider interface for Alibaba Cloud ECS.
package aliyun

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/DesistDaydream/tools/pkg/cloud"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	ecs "github.com/alibabacloud-go/ecs-20140526/v7/client"
	"github.com/alibabacloud-go/tea/dara"
)

var logFile *os.File

func init() {
	logDir := "./logs"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		fmt.Printf("create log dir failed: %v\n", err)
		return
	}
	logPath := filepath.Join(logDir, fmt.Sprintf("cloud-whitelist_%s.log", time.Now().Format("20060102")))
	var err error
	logFile, err = os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("open log file failed: %v\n", err)
	}
}

func logf(format string, args ...interface{}) {
	if logFile == nil {
		return
	}
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	line := fmt.Sprintf("[%s] "+format+"\n", append([]interface{}{timestamp}, args...)...)
	logFile.WriteString(line)
	logFile.Sync()
}

// regions lists the Alibaba Cloud regions to enumerate.
var regions = []string{
	"cn-beijing",
}

// Provider implements cloud.Provider for Alibaba Cloud ECS security groups.
type Provider struct{}

// Name returns the display name.
func (p *Provider) Name() string { return "阿里云" }

// AddIngressRule enumerates all ECS security groups across all regions and
// adds an allow-all-ports TCP+UDP inbound rule for the given IP.
func (p *Provider) AddIngressRule(req cloud.AddIngressRuleReq) error {
	cidr := req.IP + "/32"
	var addedCount int
	var errs []string
	var authErr error

	logf("AddIngressRule started, IP: %s, Description: %s", req.IP, req.Description)

	for _, region := range regions {
		logf("Processing region: %s", region)

		client, err := newClient(region, req.AccessKeyID, req.AccessKeySecret)
		if err != nil {
			errMsg := fmt.Sprintf("[%s] create client: %v", region, err)
			errs = append(errs, errMsg)
			logf("Error: %s", errMsg)
			if authErr == nil {
				authErr = err
			}
			continue
		}

		groups, err := listSecurityGroups(client, region)
		if err != nil {
			errMsg := fmt.Sprintf("[%s] list security groups: %v", region, err)
			errs = append(errs, errMsg)
			logf("Error: %s", errMsg)
			if authErr == nil {
				authErr = err
			}
			continue
		}

		logf("[%s] found %d security groups", region, len(groups))

		for _, sgID := range groups {
			if err := addRule(client, region, sgID, cidr, req.Description); err != nil {
				errMsg := fmt.Sprintf("[%s/%s] add rule: %v", region, sgID, err)
				errs = append(errs, errMsg)
				logf("Error: %s", errMsg)
				continue
			}
			logf("[%s/%s] rule added successfully", region, sgID)
			addedCount++
		}
	}

	if addedCount == 0 && len(errs) > 0 {
		logf("AddIngressRule failed: %v", errs)
		return fmt.Errorf("添加规则失败，请检查 AK/SK 是否正确")
	}

	if addedCount > 0 {
		logf("AddIngressRule completed, %d rules added", addedCount)
	} else {
		logf("AddIngressRule completed, no security groups found in any region")
	}
	return nil
}

// newClient creates an ECS client for the given region and credentials.
func newClient(region, ak, sk string) (*ecs.Client, error) {
	cfg := &openapi.Config{
		AccessKeyId:     dara.String(ak),
		AccessKeySecret: dara.String(sk),
		RegionId:        dara.String(region),
	}
	return ecs.NewClient(cfg)
}

// listSecurityGroups returns all security group IDs in the given region.
func listSecurityGroups(client *ecs.Client, region string) ([]string, error) {
	var ids []string
	var pageNumber int32 = 1
	const pageSize int32 = 50

	for {
		req := &ecs.DescribeSecurityGroupsRequest{
			RegionId:   dara.String(region),
			PageSize:   dara.Int32(pageSize),
			PageNumber: dara.Int32(pageNumber),
		}

		resp, err := client.DescribeSecurityGroups(req)
		if err != nil {
			return nil, err
		}

		body := resp.Body
		if body == nil || body.SecurityGroups == nil {
			break
		}

		for _, sg := range body.SecurityGroups.SecurityGroup {
			if sg.SecurityGroupId != nil {
				ids = append(ids, *sg.SecurityGroupId)
			}
		}

		total := int32(0)
		if body.TotalCount != nil {
			total = *body.TotalCount
		}
		if pageNumber*pageSize >= total {
			break
		}
		pageNumber++
	}
	return ids, nil
}

// addRule adds TCP and UDP inbound allow-all-ports rules for cidr to sgID.
func addRule(client *ecs.Client, region, sgID, cidr, description string) error {
	// protocols := []string{"tcp", "udp"}
	protocols := []string{"tcp"}
	for _, proto := range protocols {
		req := &ecs.AuthorizeSecurityGroupRequest{
			RegionId:        dara.String(region),
			SecurityGroupId: dara.String(sgID),
			IpProtocol:      dara.String(proto),
			PortRange:       dara.String("1/65535"),
			SourceCidrIp:    dara.String(cidr),
			Description:     dara.String(description),
			Priority:        dara.String("1"),
			Policy:          dara.String("accept"),
		}
		if _, err := client.AuthorizeSecurityGroup(req); err != nil {
			return fmt.Errorf("authorize %s: %w", proto, err)
		}
	}
	return nil
}
