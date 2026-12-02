/*
Copyright 2023 Reactive Tech Limited.
"Reactive Tech Limited" is a company located in England, United Kingdom.
https://www.reactive-tech.io

Lead Developer: Alex Arica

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
package test

import (
	"context"
	"log"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	schedulingv1 "k8s.io/api/scheduling/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	postgresv1 "reactive-tech.io/kubegres/api/v1"
	"reactive-tech.io/kubegres/internal/test/resourceConfigs"
	"reactive-tech.io/kubegres/internal/test/util"
	"reactive-tech.io/kubegres/internal/test/util/testcases"
)

var _ = Describe("Setting Kubegres spec 'scheduler.priorityClassName'", func() {

	var test = SpecPriorityClassNameTest{}

	BeforeEach(func() {
		//Skip("Temporarily skipping test")

		namespace := resourceConfigs.DefaultNamespace
		test.resourceRetriever = util.CreateTestResourceRetriever(k8sClientTest, namespace)
		test.resourceCreator = util.CreateTestResourceCreator(k8sClientTest, test.resourceRetriever, namespace)
		test.dbQueryTestCases = testcases.InitDbQueryTestCases(test.resourceCreator, resourceConfigs.KubegresResourceName)
	})

	AfterEach(func() {
		if !test.keepCreatedResourcesForNextTest {
			test.resourceCreator.DeleteAllTestResources()
		} else {
			test.keepCreatedResourcesForNextTest = false
		}
	})

	Context("GIVEN new Kubegres is created without spec 'scheduler.priorityClassName' and with spec 'replica' set to 3", func() {

		It("THEN 1 primary and 2 replica should be created without a priorityClassName", func() {

			log.Print("START OF: Test 'GIVEN new Kubegres is created without spec 'scheduler.priorityClassName' and with spec 'replica' set to 3'")

			test.givenNewKubegresSpecIsSetTo("", 3)

			test.whenKubegresIsCreated()

			test.thenPodsStatesShouldBe("", 1, 2)

			test.thenDeployedKubegresSpecShouldBeSetTo("")

			test.dbQueryTestCases.ThenWeCanSqlQueryPrimaryDb()
			test.dbQueryTestCases.ThenWeCanSqlQueryReplicaDb()

			log.Print("END OF: Test 'GIVEN new Kubegres is created without spec 'scheduler.priorityClassName' and with spec 'replica' set to 3'")
		})
	})

	Context("GIVEN new Kubegres is created with spec 'scheduler.priorityClassName' set to 'kubegres-high' and spec 'replica' set to 3 and later it is updated to 'kubegres-low'", func() {

		It("GIVEN new Kubegres is created with spec 'scheduler.priorityClassName' set to 'kubegres-high' THEN 1 primary and 2 replica should be created with that priorityClassName", func() {

			log.Print("START OF: Test 'GIVEN new Kubegres is created with spec 'scheduler.priorityClassName' set to 'kubegres-high'")

			test.whenPriorityClassIsCreated("kubegres-high", 1000000)

			test.givenNewKubegresSpecIsSetTo("kubegres-high", 3)

			test.whenKubegresIsCreated()

			test.thenPodsStatesShouldBe("kubegres-high", 1, 2)

			test.thenDeployedKubegresSpecShouldBeSetTo("kubegres-high")

			test.dbQueryTestCases.ThenWeCanSqlQueryPrimaryDb()
			test.dbQueryTestCases.ThenWeCanSqlQueryReplicaDb()

			test.keepCreatedResourcesForNextTest = true

			log.Print("END OF: Test 'GIVEN new Kubegres is created with spec 'scheduler.priorityClassName' set to 'kubegres-high'")
		})

		It("GIVEN existing Kubegres is updated with spec 'scheduler.priorityClassName' set to 'kubegres-low' THEN 1 primary and 2 replica should be re-deployed with that priorityClassName", func() {

			log.Print("START OF: Test 'GIVEN existing Kubegres is updated with spec 'scheduler.priorityClassName' set to 'kubegres-low'")

			test.whenPriorityClassIsCreated("kubegres-low", 1000)

			test.givenExistingKubegresSpecIsSetTo("kubegres-low")

			test.whenKubernetesIsUpdated()

			test.thenPodsStatesShouldBe("kubegres-low", 1, 2)

			test.thenDeployedKubegresSpecShouldBeSetTo("kubegres-low")

			test.dbQueryTestCases.ThenWeCanSqlQueryPrimaryDb()
			test.dbQueryTestCases.ThenWeCanSqlQueryReplicaDb()

			log.Print("END OF: Test 'GIVEN existing Kubegres is updated with spec 'scheduler.priorityClassName' set to 'kubegres-low'")
		})
	})

})

type SpecPriorityClassNameTest struct {
	keepCreatedResourcesForNextTest bool
	kubegresResource                *postgresv1.Kubegres
	dbQueryTestCases                testcases.DbQueryTestCases
	resourceCreator                 util.TestResourceCreator
	resourceRetriever               util.TestResourceRetriever
}

func (r *SpecPriorityClassNameTest) givenNewKubegresSpecIsSetTo(priorityClassName string, specNbreReplicas int32) {
	r.kubegresResource = resourceConfigs.LoadKubegresYaml()
	r.kubegresResource.Spec.Replicas = &specNbreReplicas
	r.kubegresResource.Spec.Scheduler.PriorityClassName = priorityClassName
}

func (r *SpecPriorityClassNameTest) givenExistingKubegresSpecIsSetTo(priorityClassName string) {
	var err error
	r.kubegresResource, err = r.resourceRetriever.GetKubegres()

	if err != nil {
		log.Println("Error while getting Kubegres resource : ", err)
		Expect(err).Should(Succeed())
		return
	}

	r.kubegresResource.Spec.Scheduler.PriorityClassName = priorityClassName
}

func (r *SpecPriorityClassNameTest) whenPriorityClassIsCreated(name string, value int32) {
	priorityClass := &schedulingv1.PriorityClass{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Value:      value,
	}
	err := k8sClientTest.Create(context.Background(), priorityClass)
	if err != nil && !apierrors.IsAlreadyExists(err) {
		log.Println("Error while creating PriorityClass resource : ", err)
		Expect(err).Should(Succeed())
	}
}

func (r *SpecPriorityClassNameTest) whenKubegresIsCreated() {
	r.resourceCreator.CreateKubegres(r.kubegresResource)
}

func (r *SpecPriorityClassNameTest) whenKubernetesIsUpdated() {
	r.resourceCreator.UpdateResource(r.kubegresResource, "Kubegres")
}

func (r *SpecPriorityClassNameTest) thenPodsStatesShouldBe(priorityClassName string, nbrePrimary, nbreReplicas int) bool {
	return Eventually(func() bool {

		kubegresResources, err := r.resourceRetriever.GetKubegresResources()
		if err != nil && !apierrors.IsNotFound(err) {
			log.Println("ERROR while retrieving Kubegres kubegresResources")
			return false
		}

		for _, resource := range kubegresResources.Resources {
			currentPriorityClassName := resource.Pod.Spec.PriorityClassName
			if currentPriorityClassName != priorityClassName {
				log.Println("Pod '" + resource.Pod.Name + "' doesn't have the expected priorityClassName: '" + priorityClassName + "'. " +
					"Current value: '" + currentPriorityClassName + "'. Waiting...")
				return false
			}
		}

		if kubegresResources.AreAllReady &&
			kubegresResources.NbreDeployedPrimary == nbrePrimary &&
			kubegresResources.NbreDeployedReplicas == nbreReplicas {

			time.Sleep(resourceConfigs.TestRetryInterval)
			log.Println("Deployed and Ready StatefulSets check successful")
			return true
		}

		return false

	}, resourceConfigs.TestTimeout, resourceConfigs.TestRetryInterval).Should(BeTrue())
}

func (r *SpecPriorityClassNameTest) thenDeployedKubegresSpecShouldBeSetTo(priorityClassName string) {
	var err error
	r.kubegresResource, err = r.resourceRetriever.GetKubegres()

	if err != nil {
		log.Println("Error while getting Kubegres resource : ", err)
		Expect(err).Should(Succeed())
		return
	}

	Expect(r.kubegresResource.Spec.Scheduler.PriorityClassName).Should(Equal(priorityClassName))
}
