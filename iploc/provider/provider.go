package provider

var (
	store = map[string]IpGeoProvider{}
)

type IpGeoProvider interface {
	Name() string
	Get(ip string) (string, error)
}

func Register(name string, pvd IpGeoProvider) {
	store[name] = pvd
}

func Get(name string) IpGeoProvider {
	return store[name]
}
