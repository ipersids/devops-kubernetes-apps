/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	stablev1 "github.com/ipersids/devops-kubernetes-apps/dummysite-controller/api/v1"
)

// DummySiteReconciler reconciles a DummySite object
type DummySiteReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=stable.dwk,resources=dummysites,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=stable.dwk,resources=dummysites/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=stable.dwk,resources=dummysites/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.25.0/pkg/reconcile
func (r *DummySiteReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// Read dummysite
	var site stablev1.DummySite
	if err := r.Get(ctx, req.NamespacedName, &site); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// Labels for service to find a pod
	labels := map[string]string{"app": "dummysite", "dummysite": site.Name}

	// Create/update deployment
	dep := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: site.Name, Namespace: site.Namespace}}
	if _, err := controllerutil.CreateOrUpdate(ctx, r.Client, dep, func() error {
		// Reference yaml:
		//
		// spec:
		// selector:
		//   matchLabels: {app: dummysite, dummysite: dummysite-sample}
		// template:
		//   metadata:
		//     labels: {app: dummysite, dummysite: dummysite-sample}
		//   spec:
		//     volumes:
		//       - name: site
		//         emptyDir: {}
		//     initContainers:
		//       - name: fetch
		//         image: curlimages/curl
		//         command: ["curl", "-fsSL", "-A", "dummysite/1.0", "-o", "/site/index.html", "--url", "https://example.com/"]
		//         volumeMounts:
		//           - {name: site, mountPath: /site}
		//     containers:
		//       - name: nginx
		//         image: nginx:alpine
		//         ports:
		//           - containerPort: 80
		//         volumeMounts:
		//           - {name: site, mountPath: /usr/share/nginx/html}
		//

		// Go implementation
		dep.Spec.Selector = &metav1.LabelSelector{MatchLabels: labels}
		dep.Spec.Template.Labels = labels

		dep.Spec.Template.Spec.Volumes = []corev1.Volume{{
			Name:         "site",
			VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}},
		}}

		dep.Spec.Template.Spec.InitContainers = []corev1.Container{{
			Name:         "fetch",
			Image:        "curlimages/curl",
			Command:      []string{"curl", "-fsSL", "-A", "dummysite/1.0", "-o", "/site/index.html", "--url", site.Spec.WebsiteURL},
			VolumeMounts: []corev1.VolumeMount{{Name: "site", MountPath: "/site"}},
		}}

		dep.Spec.Template.Spec.Containers = []corev1.Container{{
			Name:         "nginx",
			Image:        "nginx:alpine",
			Ports:        []corev1.ContainerPort{{ContainerPort: 80}},
			VolumeMounts: []corev1.VolumeMount{{Name: "site", MountPath: "/usr/share/nginx/html"}},
		}}

		return controllerutil.SetControllerReference(&site, dep, r.Scheme)
	}); err != nil {
		return ctrl.Result{}, err
	}

	// Create/update service
	svc := &corev1.Service{ObjectMeta: metav1.ObjectMeta{Name: site.Name, Namespace: site.Namespace}}
	if _, err := controllerutil.CreateOrUpdate(ctx, r.Client, svc, func() error {
		svc.Spec.Selector = labels
		svc.Spec.Ports = []corev1.ServicePort{{Port: 80, TargetPort: intstr.FromInt32(80), Protocol: corev1.ProtocolTCP}}

		return controllerutil.SetControllerReference(&site, svc, r.Scheme)
	}); err != nil {
		return ctrl.Result{}, err
	}

	log.Info("reconciled", "url", site.Spec.WebsiteURL)

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *DummySiteReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&stablev1.DummySite{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Named("dummysite").
		Complete(r)
}
