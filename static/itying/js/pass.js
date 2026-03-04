(function ($){
    $(function(){
        loginApp.init();
    })

    var loginApp={
        init:function(){
            this.getCaptcha()//获取验证码
            this.captchaImageChage()//点击图片更换验证码，重新执行上面的getCaptcha()函数
            this.initRegisterStep1()//用户注册的第一步
            this.initRegisterStep2()//用户注册的第二步
            this.initRegisterStep3()//用户注册的第三步
			this.initDoLogin()//处理用户首页的登录请求
        },
        //请求/admin/captcha路由获取对应的验证码id和图片
        getCaptcha:function(){
            $.get("/pass/captcha?t="+Math.random(),function(response){

                $("#captchaId").val(response.captchaId)
                $("#captchaImg").attr("src",response.captImage)
            })
        },
        //点击图片更换验证码,点击之后再次执行 生成验证码的函数
        captchaImageChage:function(){
            var _that=this;//保存当前的作用域
            $("#captchaImg").click(function(){
                //再次执行一次上面的方法
                _that.getCaptcha()
            })
        },
        initRegisterStep1:function(){
            //发送验证码
            var _that=this;//保存当前的作用域
			$("#registerButton").click(function () {
				//验证验证码是否正确
				var phone = $('#phone').val();
				var verifyCode = $('#verifyCode').val();
				var captchaId = $("#captchaId").val();
				$(".error").html("")//让error错误信息等于空

				var reg = /^[\d]{11}$/;
				if (!reg.test(phone)) {
					$(".error").html("Error：手机号输入错误");
					return false;
				}
				if (verifyCode.length < 2) {
					$(".error").html("Error：图形验证码长度不合法")
					return false;
				}				
				

				$.get("/pass/sendCode",{"phone":phone,"verifyCode":verifyCode,"captchaId":captchaId},function(response){
					if(response.success==true){
						//注册第一步验证成功的话，则跳转到注册的第二步，并且把后台传过来的签名sign和验证码verifyCode传入到跳转的URL地址中
						location.href="/pass/registerStep2?sign="+response.sign+"&verifyCode="+verifyCode
                        
					}else{
						//输出错误信息
						$(".error").html("error"+response.message+",请重新输入")
                        //刷新验证码，重新调用getCaptcha()函数
                        _that.getCaptcha()
                        
					}
				})
			})
        },
        initRegisterStep2:function(){
			$(function () {
					var timer = 10;
					function Countdown() {
						if (timer >= 1) {
							timer -= 1;
							$("#sendCode").attr('disabled', true)//禁用重新发送的按钮
							$("#sendCode").html('重新发送(' + timer + ')')//将倒计时写入到sendCode按钮中
							//开启定时器，表示一秒钟执行一次这个函数
							setTimeout(function () {
								Countdown();
							}, 1000)
						} else {
							$("#sendCode").attr('disabled', false)
							$("#sendCode").html('重新发送')
						}

					}
					Countdown();//调用重新发送倒计时的函数

					$("#sendCode").click(function () {
						timer = 10;
						Countdown();
						var phone=$('#phone').val()//获取手机号
						var sign=$('#sign').val()//获取签名
						var verifyCode=$('#verifyCode').val()//获取图形验证码
						var captchaId="resend"

						//使用js请求后台路由，重新进行验证码验证
						$.get("/pass/sendCode",{"phone":phone,"verifyCode":verifyCode,"captchaId":captchaId},function(response){
							console.log(response)
						})
					})
				})
				
				$(function (){
					$("#nextStep").click(function(){
						var sign=$("#sign").val()//获取签名的值
						var smscode=$("#smscode").val()//获取用户输入的验证码

						//请求接口对签名和验证码进行验证
						$.get("/pass/validateSmsCode",{sign:sign,smscode:smscode},function(response){
							if(response.success==true){
								console.log(response)
								location.href="/pass/registerStep3?sign="+sign+"&smscode="+smscode
							}else{
								console.log(response)
								$(".error").html("error"+response.message)
							}
						})
					})
				})
		},
        initRegisterStep3:function(){
			$(function(){
				$("#form").submit(function(){
					$(".error").html("")
					var password=$('#password').val();
					var rpassword=$('#rpassword').val();

					if(password.length<6){
						$(".error").html("Error：密码的长度不能小于6位")						
						return false;
					}					
					if(password!=rpassword){							
						$(".error").html("Error：密码和确认密码不一致")
						return false;
					}
					return true;

				})
			})
		},
		initDoLogin:function(){
				var _that=this
				$("#doLogin").click(function(){
				$(".error").html("")
				var phone=$("#phone").val()//获取用户输入的手机号
				var password=$("#password").val()//获取用户输入的密码
				var captchaId=$("#captchaId").val()//获取页面保存的验证码id
				var captchaVal=$("#captchaVal").val()//获取用户输入的验证码
				var prevPage=$("#prevPage").val()//获取页面保存的上一个页面的地址
				var reg =/^[\d]{11}$/;
				//格式校验
				if(!reg.test(phone)){
					$(".error").html('Error:手机号输入错误');					
					return false;
				}
				if(password.length<6){
					$(".error").html('Error:密码长度不合法');						
					return false;
				}
				if(captchaVal.length<2){						
					$(".error").html('Error:验证码长度不合法');	
					return false;
				}

				//使用ajax向后端发送请求
				$.post("/pass/doLogin",{phone:phone,password:password,captchaId:captchaId,captchaVal:captchaVal},function(response){
					console.log(response)
					if(response.success==true){
						if (prevPage==""){
							location.href="/";
						}else{
							location.href=prevPage;//如果prevPage,上个页面的地址不为空的话，则跳转到上一个页面的地址
						}	
					}else{
						$(".error").html("Error:"+response.message+",请重新输入")
						_that.getCaptcha();//重新执行获取验证码的操作，达到刷新验证码的效果
					}
				})

			})
		}
    }
})($)