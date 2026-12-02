// k8s-runtime-uploader publishes the files staged under /k8s-runtime to S3.
//
// Every file is uploaded as a public-read object with the key
//
//	<KUBERNETES_VERSION>/k8s-runtime/<ARCH>/<file name>
//
// Required environment:
//
//	AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY  credentials for the bucket
//	AWS_BUCKET_NAME                            destination bucket
//	AWS_REGION                                 bucket region
//	KUBERNETES_VERSION                         RKE2 build tag, for example v1.36.6-rke2r1-build20261029
//	ARCH                                       amd64 or arm64; must match the binaries in /k8s-runtime
package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
)

const sourceDir = "/k8s-runtime"

var supportedArchs = map[string]bool{"amd64": true, "arm64": true}

func main() {
	bucket := requireEnv("AWS_BUCKET_NAME")
	region := requireEnv("AWS_REGION")
	k8sVersion := requireEnv("KUBERNETES_VERSION")
	arch := requireEnv("ARCH")
	requireEnv("AWS_ACCESS_KEY_ID")
	requireEnv("AWS_SECRET_ACCESS_KEY")

	if !supportedArchs[arch] {
		exitErrorf("ARCH must be amd64 or arm64, got %q", arch)
	}
	if !strings.HasPrefix(k8sVersion, "v") {
		// The object prefix is the tag as published by Rancher, with its leading v.
		k8sVersion = "v" + k8sVersion
	}
	prefix := path.Join(k8sVersion, "k8s-runtime", arch)

	files, err := listFiles(sourceDir)
	if err != nil {
		exitErrorf("Unable to read %s: %v", sourceDir, err)
	}
	if len(files) == 0 {
		exitErrorf("No files found under %s. The image was built without a runtime payload.", sourceDir)
	}

	sess, err := session.NewSession(&aws.Config{Region: aws.String(region)})
	if err != nil {
		exitErrorf("Unable to create AWS session: %v", err)
	}

	// Confirm the bucket is reachable with these credentials before uploading
	// anything, so a bad secret fails fast with a clear message.
	if _, err := s3.New(sess).HeadBucket(&s3.HeadBucketInput{Bucket: aws.String(bucket)}); err != nil {
		exitErrorf("Unable to access bucket %q in %s: %v", bucket, region, err)
	}

	uploader := s3manager.NewUploader(sess)
	fmt.Printf("Publishing %d objects to s3://%s/%s/\n", len(files), bucket, prefix)
	for _, local := range files {
		key := path.Join(prefix, filepath.Base(local))
		if err := upload(uploader, bucket, key, local); err != nil {
			exitErrorf("Unable to upload %q to s3://%s/%s: %v", local, bucket, key, err)
		}
		fmt.Printf("uploaded s3://%s/%s\n", bucket, key)
	}
	fmt.Printf("Published %s runtime for %s to s3://%s/%s/\n", arch, k8sVersion, bucket, prefix)
}

// listFiles returns the regular files directly under dir, sorted by name.
// Subdirectories are rejected: the publish layout is flat.
func listFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() {
			return nil, fmt.Errorf("unexpected directory %q; the publish layout must be flat", e.Name())
		}
		files = append(files, filepath.Join(dir, e.Name()))
	}
	sort.Strings(files)
	return files, nil
}

func upload(uploader *s3manager.Uploader, bucket, key, local string) error {
	f, err := os.Open(local)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = uploader.Upload(&s3manager.UploadInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   f,
		ACL:    aws.String("public-read"),
	})
	return err
}

func requireEnv(name string) string {
	v := os.Getenv(name)
	if v == "" {
		exitErrorf("%s is not set", name)
	}
	return v
}

func exitErrorf(msg string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, msg+"\n", args...)
	os.Exit(1)
}
