package cerificate

type CertificateLoaderService interface {
	Load()
}

type CertificateLoader struct {
}

func NewCertificateLoader() (CertificateLoaderService, error) {
	return &CertificateLoader{}, nil
}

func (l *CertificateLoader) Load() {

}
