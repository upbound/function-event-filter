package main

import (
	"context"
	"encoding/json"
	"fmt"

	"google.golang.org/protobuf/types/known/structpb"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"

	"github.com/crossplane/function-sdk-go/errors"
	"github.com/crossplane/function-sdk-go/logging"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/request"
	"github.com/crossplane/function-sdk-go/response"
	"github.com/crossplane/function-template-go/input/v1alpha1"
)

// Function returns whatever response you ask it to.
type Function struct {
	fnv1.UnimplementedFunctionRunnerServiceServer

	log logging.Logger
}

// RunFunction runs the Function.
func (f *Function) RunFunction(_ context.Context, req *fnv1.RunFunctionRequest) (*fnv1.RunFunctionResponse, error) {
	f.log.Info("Running function", "tag", req.GetMeta().GetTag())

	rsp := response.To(req, response.DefaultTTL)

	if f.shouldIgnore(req) {
		response.ConditionTrue(rsp, "FunctionSuccess", "Success").TargetCompositeAndClaim()
		response.Normal(rsp, "received an ignored resource, skipping")
		return rsp, nil
	}

	fctx := req.GetContext()
	if len(fctx.AsMap()) == 0 {
		// init map
		fctx.Fields = make(map[string]*structpb.Value)
	}
	_, ok := fctx.GetFields()["ops.upbound.io/ignored-resource"]
	if !ok {
		// If we don't yet have a value here, default to ignore. Otherwise
		// keep whatever value was passed in.
		fctx.Fields["ops.upbound.io/ignored-resource"] = structpb.NewBoolValue(true)
	}
	rsp.Context = fctx

	in := &v1alpha1.Input{}
	if err := request.GetInput(req, in); err != nil {
		// You can set a custom status condition on the claim. This allows you to
		// communicate with the user. See the link below for status condition
		// guidance.
		// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties
		response.ConditionFalse(rsp, "FunctionSuccess", "InternalError").
			WithMessage("Something went wrong.").
			TargetCompositeAndClaim()

		// You can emit an event regarding the claim. This allows you to communicate
		// with the user. Note that events should be used sparingly and are subject
		// to throttling; see the issue below for more information.
		// https://github.com/crossplane/crossplane/issues/5802
		response.Warning(rsp, errors.New("something went wrong")).
			TargetCompositeAndClaim()

		response.Fatal(rsp, errors.Wrapf(err, "cannot get Function input from %T", req))
		return rsp, nil
	}

	rr, err := request.GetRequiredResources(req)
	if err != nil {
		response.Fatal(rsp, errors.Wrapf(err, "cannot get Function extra resources from %T", req))
		return rsp, err
	}

	// TODO(tnthornton) reference const from c/c instead. Currently too many
	// conflicting dependencies are pulled in when updating c/c in this repo.
	rs, ok := rr["ops.crossplane.io/watched-resource"]
	if !ok {
		f.log.Debug("no resource to process")
		response.ConditionTrue(rsp, "FunctionSuccess", "Success").TargetCompositeAndClaim()
		return rsp, nil
	}

	if len(rs) != 1 {
		response.Fatal(rsp, errors.New("too many resources sent to the function. expected 1"))
		return rsp, nil
	}

	var e corev1.Event
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(rs[0].Resource.UnstructuredContent(), &e); err != nil {
		response.Fatal(rsp, errors.Wrap(err, "cannot unmarshal event"))
		return rsp, nil
	}

	if !match(in, e) {
		response.ConditionTrue(rsp, "FunctionSuccess", "Success").TargetCompositeAndClaim()
		response.Normal(rsp, fmt.Sprintf("not interested in the given event %s, skipping", types.NamespacedName{Name: e.GetName(), Namespace: e.GetNamespace()}))
		return rsp, nil
	}
	// You can set a custom status condition on the claim. This allows you to
	// communicate with the user. See the link below for status condition
	// guidance.
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties
	response.ConditionTrue(rsp, "FunctionSuccess", "Success").TargetCompositeAndClaim()
	response.Normal(rsp, "passing along given event")
	f.log.Info("shouldn't filter", "event", fmt.Sprintf("%+v", e))

	fctx.Fields["ops.upbound.io/ignored-resource"] = structpb.NewBoolValue(false)
	rsp.Context = fctx

	return rsp, nil
}

// shouldIgnore returns true if the caller has communicated that the resource
// is an ignored resource. False otherwise.
func (f *Function) shouldIgnore(req *fnv1.RunFunctionRequest) bool {
	fctx := req.GetContext()
	ignored, ok := fctx.AsMap()["ops.upbound.io/ignored-resource"]
	if ok {
		i, ok := ignored.(bool)
		if ok && i {
			return true
		}
	}
	return false
}

func match(in *v1alpha1.Input, e corev1.Event) bool { //nolint:gocyclo // This method is above our cyclomatic complexity level. Be wary of adding additional complexity.
	ib, err := json.Marshal(in.InvolvedObject)
	if err != nil {
		return false
	}
	var im map[string]any
	if err := json.Unmarshal(ib, &im); err != nil {
		return false
	}

	eb, err := json.Marshal(e.InvolvedObject)
	if err != nil {
		return false
	}
	var em map[string]string
	if err := json.Unmarshal(eb, &em); err != nil {
		return false
	}

	for k, v := range im {
		if v != "" && em[k] != v {
			return false
		}
	}

	if in.Type != "" && in.Type != e.Type {
		return false
	}

	if in.Reason != "" && in.Reason != e.Reason {
		return false
	}

	if in.Count != 0 && in.Count >= e.Count {
		return false
	}
	return true
}
