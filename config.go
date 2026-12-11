package jwt

import "time"

// JwtConf is a go-zero style configuration struct that can be embedded
// directly into a service's config file.
type JwtConf struct {
	AccessSecret  string
	AccessExpire  int64
	RefreshSecret string `json:",optional"`
	RefreshExpire int64  `json:",optional"`
}

// ToOptions converts JwtConf into an Option slice for NewJWT/MustJWT.
// AccessExpire and RefreshExpire are in seconds.
// RefreshSecret is not used: the current architecture signs with a single
// secret key, and a refreshed token is re-signed with AccessSecret.
//
//	conf := jwt.JwtConf{AccessSecret: "xxx", AccessExpire: 3600, RefreshExpire: 7200}
//	auth, err := jwt.NewJWT(append(conf.ToOptions(), jwt.WithStore(store))...)
func (c JwtConf) ToOptions() []Option {
	opts := []Option{
		WithSecretKey(c.AccessSecret),
	}

	if c.AccessExpire > 0 {
		opts = append(opts, WithValidDuration(time.Duration(c.AccessExpire)*time.Second))
	}

	if c.RefreshExpire > 0 {
		opts = append(opts, WithRefreshDuration(time.Duration(c.RefreshExpire)*time.Second))
	}

	return opts
}
