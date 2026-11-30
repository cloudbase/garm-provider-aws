// SPDX-License-Identifier: Apache-2.0
// Copyright 2024 Cloudbase Solutions SRL
//
//    Licensed under the Apache License, Version 2.0 (the "License"); you may
//    not use this file except in compliance with the License. You may obtain
//    a copy of the License at
//
//         http://www.apache.org/licenses/LICENSE-2.0
//
//    Unless required by applicable law or agreed to in writing, software
//    distributed under the License is distributed on an "AS IS" BASIS, WITHOUT
//    WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. See the
//    License for the specific language governing permissions and limitations
//    under the License.

package client

import (
	"context"
	"net/http"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/retry"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/aws/smithy-go"
	smithyhttp "github.com/aws/smithy-go/transport/http"
	"github.com/cloudbase/garm-provider-aws/config"
	"github.com/cloudbase/garm-provider-aws/internal/spec"
	"github.com/cloudbase/garm-provider-common/params"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestStartInstance(t *testing.T) {
	ctx := context.Background()
	cfg := &config.Config{
		Region:   "us-west-2",
		SubnetID: "subnet-1234567890abcdef0",
		Credentials: config.Credentials{
			CredentialType: config.AWSCredentialTypeStatic,
			StaticCredentials: config.StaticCredentials{
				AccessKeyID:     "AccessKeyID",
				SecretAccessKey: "SecretAccessKey",
				SessionToken:    "SessionToken",
			},
		},
	}
	mockClient := new(MockComputeClient)
	instanceId := "i-1234567890abcdef0"
	awsCli := &AwsCli{
		cfg:    cfg,
		client: mockClient,
	}
	mockClient.On("StartInstances", ctx, mock.MatchedBy(func(input *ec2.StartInstancesInput) bool {
		return len(input.InstanceIds) == 1 && input.InstanceIds[0] == instanceId
	}), mock.Anything).Return(&ec2.StartInstancesOutput{}, nil)

	err := awsCli.StartInstance(ctx, instanceId)
	require.NoError(t, err)

	mockClient.AssertExpectations(t)
}

func TestStopInstance(t *testing.T) {
	ctx := context.Background()
	cfg := &config.Config{
		Region:   "us-west-2",
		SubnetID: "subnet-1234567890abcdef0",
		Credentials: config.Credentials{
			CredentialType: config.AWSCredentialTypeStatic,
			StaticCredentials: config.StaticCredentials{
				AccessKeyID:     "AccessKeyID",
				SecretAccessKey: "SecretAccessKey",
				SessionToken:    "SessionToken",
			},
		},
	}
	mockClient := new(MockComputeClient)
	instanceId := "i-1234567890abcdef0"
	awsCli := &AwsCli{
		cfg:    cfg,
		client: mockClient,
	}
	mockClient.On("StopInstances", ctx, mock.MatchedBy(func(input *ec2.StopInstancesInput) bool {
		return len(input.InstanceIds) == 1 && input.InstanceIds[0] == instanceId
	}), mock.Anything).Return(&ec2.StopInstancesOutput{}, nil)

	err := awsCli.StopInstance(ctx, instanceId)
	require.NoError(t, err)

	mockClient.AssertExpectations(t)
}

func TestFindInstances(t *testing.T) {
	ctx := context.Background()
	cfg := &config.Config{
		Region:   "us-west-2",
		SubnetID: "subnet-1234567890abcdef0",
		Credentials: config.Credentials{
			CredentialType: config.AWSCredentialTypeStatic,
			StaticCredentials: config.StaticCredentials{
				AccessKeyID:     "AccessKeyID",
				SecretAccessKey: "SecretAccessKey",
				SessionToken:    "SessionToken",
			},
		},
	}
	mockClient := new(MockComputeClient)
	awsCli := &AwsCli{
		cfg:    cfg,
		client: mockClient,
	}
	instanceName := "instance-name"
	controllerID := "controllerID"
	tags := []types.Tag{
		{
			Key:   aws.String("tag:GARM_CONTROLLER_ID"),
			Value: &controllerID,
		},
		{
			Key:   aws.String("tag:Name"),
			Value: &instanceName,
		},
	}
	mockClient.On("DescribeInstances", ctx, mock.MatchedBy(func(input *ec2.DescribeInstancesInput) bool {
		return len(input.Filters) == 3
	}), mock.Anything).Return(&ec2.DescribeInstancesOutput{
		Reservations: []types.Reservation{
			{
				Instances: []types.Instance{
					{
						InstanceId: aws.String("i-1234567890abcdef0"),
						Tags:       tags,
					},
					{
						InstanceId: aws.String("i-1234567890abcdef1"),
						Tags:       tags,
					},
				},
			},
		},
	}, nil)

	instances, err := awsCli.FindInstances(ctx, controllerID, instanceName)
	require.NoError(t, err)
	require.Len(t, instances, 2)
	require.Equal(t, tags, instances[0].Tags)
	require.Equal(t, tags, instances[1].Tags)

	mockClient.AssertExpectations(t)
}

func TestFindOneInstanceWithName(t *testing.T) {
	ctx := context.Background()
	cfg := &config.Config{
		Region:   "us-west-2",
		SubnetID: "subnet-1234567890abcdef0",
		Credentials: config.Credentials{
			CredentialType: config.AWSCredentialTypeStatic,
			StaticCredentials: config.StaticCredentials{
				AccessKeyID:     "AccessKeyID",
				SecretAccessKey: "SecretAccessKey",
				SessionToken:    "SessionToken",
			},
		},
	}
	mockClient := new(MockComputeClient)
	awsCli := &AwsCli{
		cfg:    cfg,
		client: mockClient,
	}
	instanceName := "instance-name"
	controllerID := "controllerID"
	tags := []types.Tag{
		{
			Key:   aws.String("tag:GARM_CONTROLLER_ID"),
			Value: &controllerID,
		},
		{
			Key:   aws.String("tag:Name"),
			Value: &instanceName,
		},
	}
	mockClient.On("DescribeInstances", ctx, mock.MatchedBy(func(input *ec2.DescribeInstancesInput) bool {
		return len(input.Filters) == 3
	}), mock.Anything).Return(&ec2.DescribeInstancesOutput{
		Reservations: []types.Reservation{
			{
				Instances: []types.Instance{
					{
						InstanceId: aws.String("i-1234567890abcdef0"),
						Tags:       tags,
					},
				},
			},
		},
	}, nil)

	instance, err := awsCli.FindOneInstance(ctx, controllerID, instanceName)
	require.NoError(t, err)
	require.Equal(t, tags, instance.Tags)

	mockClient.AssertExpectations(t)
}

func TestFindOneInstanceWithID(t *testing.T) {
	ctx := context.Background()
	cfg := &config.Config{
		Region:   "us-west-2",
		SubnetID: "subnet-1234567890abcdef0",
		Credentials: config.Credentials{
			CredentialType: config.AWSCredentialTypeStatic,
			StaticCredentials: config.StaticCredentials{
				AccessKeyID:     "AccessKeyID",
				SecretAccessKey: "SecretAccessKey",
				SessionToken:    "SessionToken",
			},
		},
	}
	mockClient := new(MockComputeClient)
	awsCli := &AwsCli{
		cfg:    cfg,
		client: mockClient,
	}
	instanceId := "i-1234567890abcdef0"
	controllerID := "controllerID"
	mockClient.On("DescribeInstances", ctx, mock.MatchedBy(func(input *ec2.DescribeInstancesInput) bool {
		return len(input.InstanceIds) == 1 && input.InstanceIds[0] == instanceId
	}), mock.Anything).Return(&ec2.DescribeInstancesOutput{
		Reservations: []types.Reservation{
			{
				Instances: []types.Instance{
					{
						InstanceId: &instanceId,
					},
				},
			},
		},
	}, nil)

	instance, err := awsCli.FindOneInstance(ctx, controllerID, instanceId)
	require.NoError(t, err)
	require.Equal(t, instanceId, *instance.InstanceId)

	mockClient.AssertExpectations(t)
}

func TestGetInstance(t *testing.T) {
	ctx := context.Background()
	cfg := &config.Config{
		Region:   "us-west-2",
		SubnetID: "subnet-1234567890abcdef0",
		Credentials: config.Credentials{
			CredentialType: config.AWSCredentialTypeStatic,
			StaticCredentials: config.StaticCredentials{
				AccessKeyID:     "AccessKeyID",
				SecretAccessKey: "SecretAccessKey",
				SessionToken:    "SessionToken",
			},
		},
	}
	mockClient := new(MockComputeClient)
	awsCli := &AwsCli{
		cfg:    cfg,
		client: mockClient,
	}
	instanceID := "i-1234567890abcdef0"
	mockClient.On("DescribeInstances", ctx, mock.MatchedBy(func(input *ec2.DescribeInstancesInput) bool {
		return len(input.InstanceIds) == 1 && input.InstanceIds[0] == instanceID
	}), mock.Anything).Return(&ec2.DescribeInstancesOutput{
		Reservations: []types.Reservation{
			{
				Instances: []types.Instance{
					{
						InstanceId: aws.String(instanceID),
					},
				},
			},
		},
	}, nil)

	instance, err := awsCli.GetInstance(ctx, instanceID)
	require.NoError(t, err)
	require.Equal(t, instanceID, *instance.InstanceId)
}

func TestTerminateInstance(t *testing.T) {
	ctx := context.Background()
	cfg := &config.Config{
		Region:   "us-west-2",
		SubnetID: "subnet-1234567890abcdef0",
		Credentials: config.Credentials{
			CredentialType: config.AWSCredentialTypeStatic,
			StaticCredentials: config.StaticCredentials{
				AccessKeyID:     "AccessKeyID",
				SecretAccessKey: "SecretAccessKey",
				SessionToken:    "SessionToken",
			},
		},
	}
	mockClient := new(MockComputeClient)
	awsCli := &AwsCli{
		cfg:    cfg,
		client: mockClient,
	}
	poolID := "poolID"
	tags := []types.Tag{
		{
			Key:   aws.String("tag:GARM_POOL_ID"),
			Value: &poolID,
		},
	}
	mockClient.On("DescribeInstances", ctx, mock.MatchedBy(func(input *ec2.DescribeInstancesInput) bool {
		return len(input.Filters) == 2 && input.Filters[0].Name == aws.String("tag:GARM_POOL_ID")
	}), mock.Anything).Return(&ec2.DescribeInstancesOutput{
		Reservations: []types.Reservation{
			{
				Instances: []types.Instance{
					{
						Tags: tags,
					},
				},
			},
		},
	}, nil)

	mockClient.On("TerminateInstances", ctx, mock.MatchedBy(func(input *ec2.TerminateInstancesInput) bool {
		return len(input.InstanceIds) == 1
	}), mock.Anything).Return(&ec2.TerminateInstancesOutput{}, nil)

	err := awsCli.TerminateInstance(ctx, poolID)
	require.NoError(t, err)
}

func TestCreateRunningInstance(t *testing.T) {
	ctx := context.Background()
	cfg := &config.Config{
		Region:   "us-west-2",
		SubnetID: "subnet-1234567890abcdef0",
		Credentials: config.Credentials{
			CredentialType: config.AWSCredentialTypeStatic,
			StaticCredentials: config.StaticCredentials{
				AccessKeyID:     "AccessKeyID",
				SecretAccessKey: "SecretAccessKey",
				SessionToken:    "SessionToken",
			},
		},
	}
	mockClient := new(MockComputeClient)
	awsCli := &AwsCli{
		cfg:    cfg,
		client: mockClient,
	}
	instanceID := "i-1234567890abcdef0"
	spec.DefaultToolFetch = func(osType params.OSType, osArch params.OSArch, tools []params.RunnerApplicationDownload) (params.RunnerApplicationDownload, error) {
		return params.RunnerApplicationDownload{
			OS:           aws.String("linux"),
			Architecture: aws.String("amd64"),
			DownloadURL:  aws.String("MockURL"),
			Filename:     aws.String("garm-runner"),
		}, nil
	}
	spec := &spec.RunnerSpec{
		Region: "us-west-2",
		Tools: params.RunnerApplicationDownload{
			OS:           aws.String("linux"),
			Architecture: aws.String("amd64"),
			DownloadURL:  aws.String("MockURL"),
			Filename:     aws.String("garm-runner"),
		},
		BootstrapParams: params.BootstrapInstance{
			Name:   "instance-name",
			OSType: "linux",
			Image:  "ami-12345678",
			Flavor: "t2.micro",
			PoolID: "poolID",
		},
		SubnetID:     "subnet-1234567890abcdef0",
		SSHKeyName:   aws.String("SSHKeyName"),
		ControllerID: "controllerID",
	}
	mockClient.On("DescribeImages", ctx, mock.Anything, mock.Anything).Return(&ec2.DescribeImagesOutput{
		Images: []types.Image{
			{
				ImageId:        aws.String("ami-12345678"),
				RootDeviceName: aws.String("/dev/abcd"),
			},
		},
	}, nil)
	mockClient.On("RunInstances", ctx, mock.MatchedBy(func(input *ec2.RunInstancesInput) bool {
		return len(input.BlockDeviceMappings) == 1 && *input.BlockDeviceMappings[0].DeviceName == "/dev/abcd"
	}), mock.Anything).Return(&ec2.RunInstancesOutput{
		Instances: []types.Instance{
			{
				InstanceId: aws.String(instanceID),
				KeyName:    aws.String("SSHKeyName"),
			},
		},
	}, nil)

	instance, err := awsCli.CreateRunningInstance(ctx, spec)
	require.NoError(t, err)
	require.Equal(t, instanceID, instance)
}

func newFallbackTestCli(t *testing.T) (*AwsCli, *MockComputeClient, *spec.RunnerSpec) {
	t.Helper()
	mockClient := new(MockComputeClient)
	awsCli := &AwsCli{
		cfg:    &config.Config{Region: "us-west-2", SubnetID: "subnet-00000000"},
		client: mockClient,
	}
	runnerSpec := &spec.RunnerSpec{
		Region: "us-west-2",
		Tools: params.RunnerApplicationDownload{
			OS:           aws.String("linux"),
			Architecture: aws.String("amd64"),
			DownloadURL:  aws.String("MockURL"),
			Filename:     aws.String("garm-runner"),
		},
		BootstrapParams: params.BootstrapInstance{
			Name:   "instance-name",
			OSType: "linux",
			Image:  "ami-12345678",
			Flavor: "t2.micro",
			PoolID: "poolID",
		},
		SubnetID:     "subnet-00000000",
		SubnetIDs:    []string{"subnet-aaaaaaaa", "subnet-bbbbbbbb", "subnet-cccccccc"},
		ControllerID: "controllerID",
	}
	mockClient.On("DescribeImages", mock.Anything, mock.Anything, mock.Anything).Return(&ec2.DescribeImagesOutput{
		Images: []types.Image{{ImageId: aws.String("ami-12345678"), RootDeviceName: aws.String("/dev/abcd")}},
	}, nil)
	return awsCli, mockClient, runnerSpec
}

func inSubnet(subnetID string) interface{} {
	return mock.MatchedBy(func(input *ec2.RunInstancesInput) bool {
		return input.SubnetId != nil && *input.SubnetId == subnetID
	})
}

func TestCreateRunningInstanceFallsBackOnCapacity(t *testing.T) {
	ctx := context.Background()
	awsCli, mockClient, runnerSpec := newFallbackTestCli(t)

	var tokens []string
	recordToken := func(args mock.Arguments) {
		input := args.Get(1).(*ec2.RunInstancesInput)
		if input.ClientToken != nil {
			tokens = append(tokens, *input.ClientToken)
		}
		// Simulate the SDK's idempotency middleware, which writes the token it
		// generates back into the input.
		input.ClientToken = aws.String("token-" + *input.SubnetId)
	}
	iceErr := &smithy.GenericAPIError{Code: "InsufficientInstanceCapacity", Message: "no capacity"}
	mockClient.On("RunInstances", ctx, inSubnet("subnet-aaaaaaaa"), mock.Anything).Run(recordToken).Return((*ec2.RunInstancesOutput)(nil), iceErr).Once()
	mockClient.On("RunInstances", ctx, inSubnet("subnet-bbbbbbbb"), mock.Anything).Run(recordToken).Return(&ec2.RunInstancesOutput{
		Instances: []types.Instance{{InstanceId: aws.String("i-bbbbbbbb")}},
	}, nil).Once()

	instance, err := awsCli.CreateRunningInstance(ctx, runnerSpec)
	require.NoError(t, err)
	require.Equal(t, "i-bbbbbbbb", instance)
	require.Empty(t, tokens, "each attempt must start without a ClientToken")
	mockClient.AssertNotCalled(t, "RunInstances", ctx, inSubnet("subnet-cccccccc"), mock.Anything)
	mockClient.AssertExpectations(t)
}

func TestCreateRunningInstanceAllSubnetsOutOfCapacity(t *testing.T) {
	ctx := context.Background()
	awsCli, mockClient, runnerSpec := newFallbackTestCli(t)

	last := len(runnerSpec.SubnetIDs) - 1
	for i, subnetID := range runnerSpec.SubnetIDs {
		// Every attempt but the last skips the SDK's capacity retries.
		wantOptFns := 1
		if i == last {
			wantOptFns = 0
		}
		mockClient.On("RunInstances", ctx, inSubnet(subnetID), withOptFns(wantOptFns)).Return(
			(*ec2.RunInstancesOutput)(nil), &smithy.GenericAPIError{Code: "InsufficientInstanceCapacity", Message: "no capacity"}).Once()
	}

	_, err := awsCli.CreateRunningInstance(ctx, runnerSpec)
	require.ErrorContains(t, err, "no capacity in any subnet: subnet subnet-aaaaaaaa: ")
	for _, subnetID := range runnerSpec.SubnetIDs {
		require.ErrorContains(t, err, subnetID)
	}
	require.NotContains(t, err.Error(), "\n")
	var apiErr smithy.APIError
	require.ErrorAs(t, err, &apiErr)
	mockClient.AssertExpectations(t)
}

func TestCreateRunningInstanceSingleSubnetOutOfCapacity(t *testing.T) {
	ctx := context.Background()
	awsCli, mockClient, runnerSpec := newFallbackTestCli(t)
	runnerSpec.SubnetIDs = nil

	mockClient.On("RunInstances", ctx, inSubnet("subnet-00000000"), withOptFns(0)).Return(
		(*ec2.RunInstancesOutput)(nil), &smithy.GenericAPIError{Code: "InsufficientInstanceCapacity", Message: "no capacity"}).Once()

	_, err := awsCli.CreateRunningInstance(ctx, runnerSpec)
	require.EqualError(t, err, "failed to create instance: api error InsufficientInstanceCapacity: no capacity")
	mockClient.AssertExpectations(t)
}

func withOptFns(n int) interface{} {
	return mock.MatchedBy(func(optFns []func(*ec2.Options)) bool {
		return len(optFns) == n
	})
}

func httpAPIError(status int, code string) error {
	return &smithyhttp.ResponseError{
		Response: &smithyhttp.Response{Response: &http.Response{StatusCode: status}},
		Err:      &smithy.GenericAPIError{Code: code, Message: code},
	}
}

func TestWithoutCapacityRetries(t *testing.T) {
	capacity := httpAPIError(500, "InsufficientInstanceCapacity")
	throttle := httpAPIError(503, "RequestLimitExceeded")
	require.True(t, retry.NewStandard().IsErrorRetryable(capacity), "the SDK retries capacity errors by default")

	opts := ec2.Options{Retryer: retry.NewStandard()}
	withoutCapacityRetries(&opts)
	require.False(t, opts.Retryer.IsErrorRetryable(capacity))
	require.True(t, opts.Retryer.IsErrorRetryable(throttle), "throttling must still be retried")
	require.Equal(t, retry.NewStandard().MaxAttempts(), opts.Retryer.MaxAttempts())
}

func TestCreateRunningInstanceStopsOnOtherErrors(t *testing.T) {
	ctx := context.Background()
	awsCli, mockClient, runnerSpec := newFallbackTestCli(t)

	mockClient.On("RunInstances", ctx, inSubnet("subnet-aaaaaaaa"), mock.Anything).Return(
		(*ec2.RunInstancesOutput)(nil), &smithy.GenericAPIError{Code: "UnauthorizedOperation", Message: "denied"}).Once()

	_, err := awsCli.CreateRunningInstance(ctx, runnerSpec)
	require.ErrorContains(t, err, "UnauthorizedOperation")
	mockClient.AssertNotCalled(t, "RunInstances", ctx, inSubnet("subnet-bbbbbbbb"), mock.Anything)
	mockClient.AssertExpectations(t)
}
