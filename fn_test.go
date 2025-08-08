package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	corev1 "k8s.io/api/core/v1"

	"github.com/crossplane/function-template-go/input/v1alpha1"
)

func TestMatch(t *testing.T) {

	type args struct {
		in *v1alpha1.Input
		e  corev1.Event
	}
	type want struct {
		match bool
	}

	cases := map[string]struct {
		args args
		want want
	}{
		"MatchesTypeOnly": {
			args: args{
				in: &v1alpha1.Input{
					Type: "Warning",
				},
				e: corev1.Event{
					Type: "Warning",
				},
			},
			want: want{
				match: true,
			},
		},
		"MatchesReasonOnly": {
			args: args{
				in: &v1alpha1.Input{
					Type: "BackOff",
				},
				e: corev1.Event{
					Type: "BackOff",
				},
			},
			want: want{
				match: true,
			},
		},
		"MatchesNameOnly": {
			args: args{
				in: &v1alpha1.Input{
					InvolvedObject: corev1.ObjectReference{
						Name: "oom-killed",
					},
				},
				e: corev1.Event{
					Type: "Warning",
					InvolvedObject: corev1.ObjectReference{
						Name: "oom-killed",
					},
				},
			},
			want: want{
				match: true,
			},
		},
		"MatchesNameAndNamespaceOnly": {
			args: args{
				in: &v1alpha1.Input{
					InvolvedObject: corev1.ObjectReference{
						Name:      "oom-killed",
						Namespace: "default",
					},
				},
				e: corev1.Event{
					Type: "Warning",
					InvolvedObject: corev1.ObjectReference{
						Name:      "oom-killed",
						Namespace: "default",
					},
				},
			},
			want: want{
				match: true,
			},
		},
		"DoesntMatchNamespace": {
			args: args{
				in: &v1alpha1.Input{
					InvolvedObject: corev1.ObjectReference{
						Name:      "oom-killed",
						Namespace: "default",
					},
				},
				e: corev1.Event{
					Type: "Warning",
					InvolvedObject: corev1.ObjectReference{
						Name:      "oom-killed",
						Namespace: "crossplane-system",
					},
				},
			},
			want: want{
				match: false,
			},
		},
		"DoesntMatchType": {
			args: args{
				in: &v1alpha1.Input{
					Type: "Normal",
					InvolvedObject: corev1.ObjectReference{
						Name:      "oom-killed",
						Namespace: "default",
					},
				},
				e: corev1.Event{
					Type: "Warning",
					InvolvedObject: corev1.ObjectReference{
						Name:      "oom-killed",
						Namespace: "default",
					},
				},
			},
			want: want{
				match: false,
			},
		},
		"DoesntMatchReason": {
			args: args{
				in: &v1alpha1.Input{
					Reason: "BackOff",
					InvolvedObject: corev1.ObjectReference{
						Name:      "oom-killed",
						Namespace: "default",
					},
				},
				e: corev1.Event{
					Type:   "Warning",
					Reason: "FailedScheduling",
					InvolvedObject: corev1.ObjectReference{
						Name:      "oom-killed",
						Namespace: "default",
					},
				},
			},
			want: want{
				match: false,
			},
		},
		"DoesntMatchKind": {
			args: args{
				in: &v1alpha1.Input{
					Type: "Normal",
					InvolvedObject: corev1.ObjectReference{
						Kind:      "Pod",
						Name:      "oom-killed",
						Namespace: "default",
					},
				},
				e: corev1.Event{
					Type: "Normal",
					InvolvedObject: corev1.ObjectReference{
						Kind:      "Deployment",
						Name:      "oom-killed",
						Namespace: "default",
					},
				},
			},
			want: want{
				match: false,
			},
		},
		"MatchFull": {
			args: args{
				in: &v1alpha1.Input{
					Type: "Normal",
					InvolvedObject: corev1.ObjectReference{
						Kind:       "Pod",
						Name:       "oom-killed",
						Namespace:  "default",
						APIVersion: "v1",
					},
				},
				e: corev1.Event{
					Type: "Normal",
					InvolvedObject: corev1.ObjectReference{
						Kind:       "Pod",
						Name:       "oom-killed",
						Namespace:  "default",
						APIVersion: "v1",
					},
				},
			},
			want: want{
				match: true,
			},
		},
		"MatchEmptyNamespace": {
			args: args{
				in: &v1alpha1.Input{
					Type: "Normal",
					InvolvedObject: corev1.ObjectReference{
						Kind:       "Pod",
						Name:       "oom-killed",
						APIVersion: "v1",
					},
				},
				e: corev1.Event{
					Type: "Normal",
					InvolvedObject: corev1.ObjectReference{
						Kind:       "Pod",
						Name:       "oom-killed",
						Namespace:  "default",
						APIVersion: "v1",
					},
				},
			},
			want: want{
				match: true,
			},
		},
		"MatchCount": {
			args: args{
				in: &v1alpha1.Input{
					Type: "Normal",
					InvolvedObject: corev1.ObjectReference{
						Kind:       "Pod",
						Name:       "oom-killed",
						APIVersion: "v1",
					},
					Count: 1,
				},
				e: corev1.Event{
					Type: "Normal",
					InvolvedObject: corev1.ObjectReference{
						Kind:       "Pod",
						Name:       "oom-killed",
						Namespace:  "default",
						APIVersion: "v1",
					},
					Count: 2,
				},
			},
			want: want{
				match: true,
			},
		},
		"MatchNotEnoughEvents": {
			args: args{
				in: &v1alpha1.Input{
					Type: "Normal",
					InvolvedObject: corev1.ObjectReference{
						Kind:       "Pod",
						Name:       "oom-killed",
						APIVersion: "v1",
					},
					Count: 3,
				},
				e: corev1.Event{
					Type: "Normal",
					InvolvedObject: corev1.ObjectReference{
						Kind:       "Pod",
						Name:       "oom-killed",
						Namespace:  "default",
						APIVersion: "v1",
					},
					Count: 1,
				},
			},
			want: want{
				match: false,
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := match(tc.args.in, tc.args.e)

			if diff := cmp.Diff(tc.want.match, got); diff != "" {
				t.Errorf("\nmatch(...): -want rsp, +got rsp:\n%s", diff)
			}
		})
	}
}
