package creds

import (
	"encoding/json"

	"github.com/concourse/concourse/atc"
	"github.com/concourse/concourse/vars"
	"sigs.k8s.io/yaml"
)

func evaluate(variablesResolver vars.Variables, in, out any) error {
	byteParams, err := json.Marshal(in)
	if err != nil {
		return err
	}

	tpl := vars.NewTemplate(byteParams)

	bytes, err := tpl.Evaluate(variablesResolver, vars.EvaluateOpts{
		ExpectAllKeys:  true,
		EnablePrefetch: boolPtr(atc.EnableSecretVarPrefetch),
	})
	if err != nil {
		return err
	}

	return yaml.Unmarshal(bytes, out, useJSONNumber)
}

func useJSONNumber(decoder *json.Decoder) *json.Decoder {
	decoder.UseNumber()
	return decoder
}

func boolPtr(v bool) *bool {
	return &v
}
