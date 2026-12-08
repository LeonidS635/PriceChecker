package envcfg

import "os"

func (r *reader) read[T value](name string, defaultValue T, required bool, rules []rule[T]) (T, error) {
	var zero T

	raw, exists := os.LookupEnv(r.prefix + name)
	if !exists && required {
		return zero, errRequiredEnvNotSet
	}

	value := defaultValue
	if exists {
		var err error
		value, err = parseValue[T](raw)
		if err != nil {
			return zero, err
		}
	}

	if err := validateValue(value, required); err != nil {
		return zero, err
	}

	if err := checkRules(value, rules); err != nil {
		return zero, err
	}

	return value, nil
}

func (r *reader) readAs[A value, B any](name string, defaultValue A, required bool, convert func(A) (B, error), rules []rule[A]) (B, error) {
	var zero B

	if convert == nil {
		return zero, errNilConversionFunc
	}

	value, err := r.read(name, defaultValue, required, rules)
	if err != nil {
		return zero, err
	}

	return convert(value)
}
