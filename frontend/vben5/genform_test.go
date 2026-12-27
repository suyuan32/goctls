package vben5

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenFormModalData(t *testing.T) {
	g := &GenContext{
		FormType:   "modal",
		ModelName:  "CloudFile",
		FolderName: "fms",
		ViewDir:    t.TempDir(),
	}
	if err := genForm(g); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(g.ViewDir, "form.vue"))
	if err != nil {
		t.Fatal(err)
	}
	form := string(content)
	for _, want := range []string{
		"import type { CloudFileInfo } from '#/api/fms/model/cloudFileModel'",
		"import { type FormModalData, useVbenForm } from '#/adapter/form'",
		"useVbenModal<FormModalData<CloudFileInfo>>(",
		"const data = modalApi.getData()",
		"isUpdate.value = data?.isUpdate ?? false",
		"formApi.setValues(data?.record ?? {})",
		"const gridApi = modalApi.getData()?.gridApi",
		"gridApi?.reload()",
	} {
		if !strings.Contains(form, want) {
			t.Errorf("generated form.vue missing %q", want)
		}
	}
}
