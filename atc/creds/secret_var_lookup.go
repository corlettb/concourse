package creds

import (
	"github.com/concourse/concourse/vars"
)

type VariableLookupFromSecrets struct {
	Secrets     Secrets
	LookupPaths []SecretLookupPath
	Context     SecretLookupParams
}

func NewVariables(secrets Secrets, secretsLookupParams SecretLookupParams, allowRootPath bool) vars.Variables {
	return VariableLookupFromSecrets{
		Secrets:     secrets,
		LookupPaths: NewSecretLookupPathsWithParams(secrets, secretsLookupParams, allowRootPath),
		Context:     secretsLookupParams,
	}
}

func (sl VariableLookupFromSecrets) Get(ref vars.Reference) (any, bool, error) {
	val, found, err := sl.get(ref.Path)
	if err != nil {
		return nil, false, err
	}
	if !found {
		return nil, false, nil
	}
	result, err := vars.Traverse(val, ref.String(), ref.Fields)
	if err != nil {
		return nil, false, err
	}
	return result, true, nil
}

func (sl VariableLookupFromSecrets) get(path string) (any, bool, error) {
	if len(sl.LookupPaths) == 0 {
		// if no paths are specified (i.e. for fake & noop secret managers), then try 1-to-1 var->secret mapping
		result, _, found, err := GetWithParams(sl.Secrets, path, sl.Context)
		return result, found, err
	}
	// try to find a secret according to our var->secret lookup paths
	for _, rule := range sl.LookupPaths {
		// prepends any additional prefix paths to front of the path
		secretPath, err := rule.VariableToSecretPath(path)
		if err != nil {
			return nil, false, err
		}
		result, _, found, err := GetWithParams(sl.Secrets, secretPath, sl.Context)
		if err != nil {
			return nil, false, err
		}
		if !found {
			continue
		}
		return result, true, nil
	}
	return nil, false, nil
}

func (sl VariableLookupFromSecrets) List() ([]vars.Reference, error) {
	return nil, nil
}

func (sl VariableLookupFromSecrets) Prefetch(refs []vars.Reference) error {
	if _, ok := sl.Secrets.(*CachedSecrets); !ok {
		return nil
	}

	batchGetter, ok := sl.Secrets.(BatchGetSecretsWithParams)
	if !ok {
		return nil
	}

	secretPaths := map[string]struct{}{}

	if len(sl.LookupPaths) == 0 {
		for _, ref := range refs {
			if ref.Source != "" {
				continue
			}

			secretPaths[ref.Path] = struct{}{}
		}
	} else {
		for _, ref := range refs {
			if ref.Source != "" {
				continue
			}

			for _, rule := range sl.LookupPaths {
				secretPath, err := rule.VariableToSecretPath(ref.Path)
				if err != nil {
					return err
				}

				secretPaths[secretPath] = struct{}{}
			}
		}
	}

	if len(secretPaths) == 0 {
		return nil
	}

	paths := make([]string, 0, len(secretPaths))
	for path := range secretPaths {
		paths = append(paths, path)
	}

	_, err := batchGetter.GetBatchWithParams(paths, sl.Context)
	return err
}
