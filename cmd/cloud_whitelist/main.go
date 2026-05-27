package main

import (
	"fmt"

	"github.com/DesistDaydream/tools/pkg/cloud"
	"github.com/DesistDaydream/tools/pkg/cloud/aliyun"
	"github.com/DesistDaydream/tools/pkg/iputil"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// providers holds the list of supported cloud providers in display order.
var providers = []cloud.Provider{
	&aliyun.Provider{},
}

func main() {
	a := app.New()
	w := a.NewWindow("安全组白名单工具")
	w.Resize(fyne.NewSize(500, 300))

	// Build provider name list for the select widget.
	names := make([]string, len(providers))
	for i, p := range providers {
		names[i] = p.Name()
	}

	cloudSelect := widget.NewSelect(names, nil)
	cloudSelect.SetSelected(names[0])

	akEntry := widget.NewEntry()
	akEntry.SetPlaceHolder("请输入 Access Key ID")
	akEntry.SetText("LTAI5t9aLvcZyrzhDKHHCRLy")

	skEntry := widget.NewPasswordEntry()
	skEntry.SetPlaceHolder("请输入 Access Key Secret")

	descEntry := widget.NewEntry()
	descEntry.SetPlaceHolder("例如: 张三家里")

	statusLabel := widget.NewLabel("")
	statusLabel.Wrapping = fyne.TextWrapWord

	progress := widget.NewProgressBarInfinite()
	progress.Hide()

	confirmBtn := widget.NewButtonWithIcon("确定，添加白名单", theme.ConfirmIcon(), func() {
		ak := akEntry.Text
		sk := skEntry.Text
		desc := descEntry.Text

		if ak == "" || sk == "" {
			dialog.ShowError(fmt.Errorf("AK 和 SK 不能为空"), w)
			return
		}
		if desc == "" {
			dialog.ShowError(fmt.Errorf("规则描述不能为空"), w)
			return
		}

		var provider cloud.Provider
		for _, p := range providers {
			if p.Name() == cloudSelect.Selected {
				provider = p
				break
			}
		}
		if provider == nil {
			dialog.ShowError(fmt.Errorf("未选择云厂商"), w)
			return
		}

		progress.Show()
		statusLabel.SetText("正在获取本机公网 IP...")

		go func() {
			defer progress.Hide()

			ip, err := iputil.PublicIP()
			if err != nil {
				setErr(statusLabel, w, fmt.Errorf("获取公网 IP 失败: %w", err))
				return
			}

			statusLabel.SetText(fmt.Sprintf("公网 IP: %s\n正在添加规则，请稍候...", ip))

			req := cloud.AddIngressRuleReq{
				AccessKeyID:     ak,
				AccessKeySecret: sk,
				IP:              ip,
				Description:     desc,
			}

			if err := provider.AddIngressRule(req); err != nil {
				setErr(statusLabel, w, fmt.Errorf("添加规则失败: %w", err))
				return
			}

			msg := fmt.Sprintf("✅ 已将 %s 加入 %s 所有安全组的入方向白名单", ip, provider.Name())
			statusLabel.SetText(msg)
			dialog.ShowInformation("添加成功", msg, w)
		}()
	})
	confirmBtn.Importance = widget.HighImportance

	form := widget.NewForm(
		widget.NewFormItem("云厂商", cloudSelect),
		widget.NewFormItem("Access Key ID", akEntry),
		widget.NewFormItem("Access Key Secret", skEntry),
		widget.NewFormItem("规则描述", descEntry),
	)

	content := container.NewVBox(
		form,
		confirmBtn,
		progress,
		statusLabel,
	)

	w.SetContent(container.NewPadded(content))
	w.ShowAndRun()
}

// setErr updates the status label and shows an error dialog.
func setErr(label *widget.Label, w fyne.Window, err error) {
	label.SetText("❌ " + err.Error())
	dialog.ShowError(err, w)
}
