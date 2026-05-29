package main

import (
	"fmt"
	"sync"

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
	w.Resize(fyne.NewSize(500, 340))

	// ---- Cloud provider select ----
	cloudNames := make([]string, len(providers))
	for i, p := range providers {
		cloudNames[i] = p.Name()
	}
	cloudSelect := widget.NewSelect(cloudNames, nil)
	cloudSelect.SetSelected(cloudNames[0])

	// ---- Credential inputs ----
	akEntry := widget.NewEntry()
	akEntry.SetPlaceHolder("请输入 Access Key ID")
	akEntry.SetText("LTAI5t9aLvcZyrzhDKHHCRLy")

	skEntry := widget.NewPasswordEntry()
	skEntry.SetPlaceHolder("请输入 Access Key Secret")

	descEntry := widget.NewEntry()
	descEntry.SetPlaceHolder("例如: 张三家里")

	// ---- IP state (guarded by mu) ----
	var mu sync.Mutex
	var currentIP string

	// ---- Status / progress widgets ----
	ipStatusLabel := widget.NewLabel("正在获取 IP...")
	ipStatusLabel.Wrapping = fyne.TextWrapWord

	statusLabel := widget.NewLabel("")
	statusLabel.Wrapping = fyne.TextWrapWord

	progress := widget.NewProgressBarInfinite()
	progress.Hide()

	// ---- Confirm button (pre-declared so fetchIP closure can reference it) ----
	var confirmBtn *widget.Button

	// fetchIP fetches the public IP from the named provider and updates the UI.
	// The HTTP call runs in a goroutine; all resulting UI updates are posted back
	// to the main thread via fyne.Do as required by Fyne v2.5+.
	fetchIP := func(providerName string) {
		confirmBtn.Disable()
		mu.Lock()
		currentIP = ""
		mu.Unlock()
		ipStatusLabel.SetText("正在获取 IP...")

		go func() {
			ip, err := iputil.FetchIPByName(providerName)
			if err != nil {
				fyne.Do(func() {
					ipStatusLabel.SetText(fmt.Sprintf("❌ 获取 IP 失败 (%s): %v", providerName, err))
				})
				return
			}
			mu.Lock()
			currentIP = ip
			mu.Unlock()
			fyne.Do(func() {
				ipStatusLabel.SetText(fmt.Sprintf("%s  (来源: %s)", ip, providerName))
				confirmBtn.Enable()
			})
		}()
	}

	// ---- IP source select ----
	// Create without an onChange callback first; the callback references confirmBtn
	// which is not yet assigned. Both will be wired up after confirmBtn is created.
	ipProviderNames := make([]string, len(iputil.IPProviders))
	for i, p := range iputil.IPProviders {
		ipProviderNames[i] = p.Name
	}
	ipSourceSelect := widget.NewSelect(ipProviderNames, nil)

	// ---- Confirm button ----
	confirmBtn = widget.NewButtonWithIcon("确定，添加白名单", theme.ConfirmIcon(), func() {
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

		mu.Lock()
		ip := currentIP
		mu.Unlock()
		if ip == "" {
			dialog.ShowError(fmt.Errorf("尚未获取到 IP，请稍候或切换 IP 来源重试"), w)
			return
		}

		progress.Show()
		statusLabel.SetText(fmt.Sprintf("正在添加 %s 的规则，请稍候...", ip))
		confirmBtn.Disable()

		go func() {
			req := cloud.AddIngressRuleReq{
				AccessKeyID:     ak,
				AccessKeySecret: sk,
				IP:              ip,
				Description:     desc,
			}

			if err := provider.AddIngressRule(req); err != nil {
				msg := fmt.Errorf("添加规则失败: %w", err)
				fyne.Do(func() {
					progress.Hide()
					statusLabel.SetText("❌ " + msg.Error())
					confirmBtn.Enable()
					dialog.ShowError(msg, w)
				})
				return
			}

			result := fmt.Sprintf("✅ 已将 %s 加入 %s 所有安全组的入方向白名单", ip, provider.Name())
			fyne.Do(func() {
				progress.Hide()
				statusLabel.SetText(result)
				confirmBtn.Enable()
				dialog.ShowInformation("添加成功", result, w)
			})
		}()
	})
	confirmBtn.Importance = widget.HighImportance
	confirmBtn.Disable() // disabled until IP is fetched

	// Now that confirmBtn exists, wire up the onChange callback and trigger
	// the initial fetch by calling SetSelected (which fires the callback once).
	ipSourceSelect.OnChanged = func(name string) { fetchIP(name) }
	ipSourceSelect.SetSelected(ipProviderNames[0])

	// ---- Layout ----
	form := widget.NewForm(
		widget.NewFormItem("云厂商", cloudSelect),
		widget.NewFormItem("IP 来源", ipSourceSelect),
		widget.NewFormItem("当前 IP", ipStatusLabel),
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
